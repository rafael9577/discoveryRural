package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/joho/godotenv"

	"discoveryrural/internal/animal"
	"discoveryrural/internal/avistamento"
	"discoveryrural/internal/banco"
	"discoveryrural/internal/compartilhar"
	"discoveryrural/internal/config"
	"discoveryrural/internal/gamificacao"
	"discoveryrural/internal/httpx"
	"discoveryrural/internal/limitador"
	"discoveryrural/internal/usuario"
	"discoveryrural/internal/web"
)

func main() {
	_ = godotenv.Load()
	if err := executar(); err != nil {
		log.Fatal(err)
	}
}

func executar() error {
	cfg, err := config.Carregar()
	if err != nil {
		return err
	}
	if cfg.ChaveAdmin == "" {
		log.Println("aviso: ADMIN_KEY não definida; endpoints de administrador responderão 401")
	}

	ctx, parar := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer parar()

	db, err := banco.Abrir(cfg.DSN())
	if err != nil {
		return err
	}
	defer db.Close()
	if err := banco.Migrar(ctx, db); err != nil {
		return err
	}

	// Infraestrutura compartilhada
	admin := httpx.NovoAdmin(cfg.ChaveAdmin)
	ip := httpx.ExtratorIP{ConfiarProxy: cfg.ConfiarProxy}
	autenticar := autenticarSessao(db)

	// Gamificação
	servicoGamificacao := gamificacao.NovoServico(db, gamificacao.CatalogoPadrao())
	if err := servicoGamificacao.SincronizarCatalogo(ctx); err != nil {
		return err
	}

	// Avistamentos
	repoAvistamentos := avistamento.NovoRepositorioSQL(db)

	// Animais
	servicoAnimais := animal.NovoServico(
		animal.NovoRepositorioSQL(db),
		repoAvistamentos,
		animal.NovoProcessadorJPEG(),
	)
	if err := servicoAnimais.SemearPadrao(ctx); err != nil {
		log.Printf("aviso: não foi possível cadastrar os animais padrão: %v", err)
	}

	servicoAvistamentos := avistamento.NovoServico(repoAvistamentos, servicoAnimais)
	servicoAvistamentos.ConfigurarGamificacao(db, servicoGamificacao)

	handlerAvistamentos := avistamento.NovoHandler(servicoAvistamentos, limitador.Novo(1, 10*time.Second), ip)
	handlerAvistamentos.ConfigurarGamificacao(admin, autenticar)

	servicoCompartilhar := compartilhar.NovoServico(
		servicoAvistamentos,
		servicoAnimais,
		compartilhar.NovoRenderizadorJPEG(),
		carregarFuso(),
	)

	// Usuários
	servicoUsuarios, err := usuario.NovoServico(
		usuario.NovoRepositorioUsuariosSQL(db),
		usuario.NovoRepositorioSessoesSQL(db),
		usuario.NovoHasherBcrypt(),
	)
	if err != nil {
		return err
	}
	if err := servicoUsuarios.LimparSessoesExpiradas(ctx); err != nil {
		log.Printf("aviso: não foi possível limpar sessões expiradas: %v", err)
	}

	// RF011: usuário logado com papel de admin também passa nas rotas de administrador.
	admin.ViaSessao = func(r *http.Request) bool {
		u, _, err := servicoUsuarios.Autenticar(r.Context(), r.Header.Get("Authorization"))
		return err == nil && u.Papel == usuario.PapelAdmin
	}

	// RF010 e RF011: perfil consolidado e solicitação de privilégios.
	privilegios := usuario.NovoPrivilegios(servicoUsuarios, usuario.NovoRepositorioPrivilegiosSQL(db))
	handlerPerfil := usuario.NovoHandlerPerfil(servicoUsuarios, privilegios, admin,
		func(ctx context.Context, id int64) (any, error) { return servicoGamificacao.Perfil(ctx, id) },
		func(ctx context.Context, id int64, limite, offset int) (any, error) {
			return servicoAvistamentos.ListarPorUsuario(ctx, id, limite, offset)
		},
	)

	// Rotas
	mux := http.NewServeMux()
	mux.HandleFunc("/api/users/me/gamificacao", servicoGamificacao.HandlerPerfil(autenticar))

	modulos := []httpx.Registravel{
		animal.NovoHandler(servicoAnimais, admin),
		handlerAvistamentos,
		usuario.NovoHandler(servicoUsuarios, admin, limitador.Novo(10, 5*time.Minute), ip),
		compartilhar.NovoHandler(servicoCompartilhar, limitador.Novo(20, time.Minute), ip),
		web.NovoHandler(),
		handlerPerfil,
	}
	for _, m := range modulos {
		m.Registrar(mux)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Porta,
		Handler:           httpx.Observar(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	erros := make(chan error, 1)
	go func() {
		log.Println("Servidor rodando na porta " + cfg.Porta)
		erros <- srv.ListenAndServe()
	}()

	select {
	case err := <-erros:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Println("encerrando servidor...")
		fim, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()
		return srv.Shutdown(fim)
	}
	return nil
}

func autenticarSessao(db *sql.DB) func(*http.Request) (int64, bool) {
	return func(r *http.Request) (int64, bool) {
		auth := strings.TrimSpace(r.Header.Get("Authorization"))
		if !strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			return 0, false
		}
		token := strings.TrimSpace(auth[7:])
		if token == "" {
			return 0, false
		}
		sum := sha256.Sum256([]byte(token))
		hash := hex.EncodeToString(sum[:])

		var usuarioID int64
		err := db.QueryRowContext(r.Context(),
			`SELECT usuario_id FROM sessoes WHERE token_hash = ? AND expira_em > ?`,
			hash, time.Now().Unix(),
		).Scan(&usuarioID)
		if err != nil || usuarioID <= 0 {
			return 0, false
		}
		return usuarioID, true
	}
}

func carregarFuso() *time.Location {
	if fuso, err := time.LoadLocation("America/Recife"); err == nil {
		return fuso
	}
	return time.FixedZone("BRT", -3*60*60)
}
