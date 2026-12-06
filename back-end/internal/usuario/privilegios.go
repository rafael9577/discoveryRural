package usuario

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"discoveryrural/internal/falha"
)

const (
	PapelUsuario = "usuario"
	PapelAdmin   = "admin"
)

type PedidoPesquisador struct {
	Instituicao string `json:"instituicao"`
	Comprovante string `json:"comprovante"` // link do Lattes/ORCID ou e-mail institucional
}

type SolicitacaoPesquisador struct {
	ID          int64  `json:"id"`
	UsuarioID   int64  `json:"usuario_id"`
	NomeUsuario string `json:"nome_usuario"`
	Instituicao string `json:"instituicao"`
	Comprovante string `json:"comprovante"`
	Status      string `json:"status"`
	DataCriacao string `json:"data_criacao"`
}

type DecisaoSolicitacao struct {
	ID      int64 `json:"id"`
	Aprovar bool  `json:"aprovar"`
}

type RepositorioPrivilegios interface {
	CriarSolicitacao(ctx context.Context, usuarioID int64, p PedidoPesquisador) error
	ListarSolicitacoes(ctx context.Context, status string) ([]SolicitacaoPesquisador, error)
	Decidir(ctx context.Context, id int64, aprovar bool) error
}

type RepositorioPrivilegiosSQL struct{ db *sql.DB }

func NovoRepositorioPrivilegiosSQL(db *sql.DB) *RepositorioPrivilegiosSQL {
	return &RepositorioPrivilegiosSQL{db: db}
}

func (r *RepositorioPrivilegiosSQL) CriarSolicitacao(ctx context.Context, usuarioID int64, p PedidoPesquisador) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO solicitacoes_pesquisador (usuario_id, instituicao, comprovante) VALUES (?, ?, ?)",
		usuarioID, p.Instituicao, p.Comprovante)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return falha.Conflito("Você já tem uma solicitação pendente")
		}
		return falha.Interno("Erro ao criar solicitação", err)
	}
	return nil
}

func (r *RepositorioPrivilegiosSQL) ListarSolicitacoes(ctx context.Context, status string) ([]SolicitacaoPesquisador, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT s.id, s.usuario_id, u.nome_usuario, s.instituicao, s.comprovante, s.status, s.data_criacao
		FROM solicitacoes_pesquisador s JOIN usuarios u ON u.id = s.usuario_id
		WHERE s.status = ? ORDER BY s.id`, status)
	if err != nil {
		return nil, falha.Interno("Erro ao listar solicitações", err)
	}
	defer rows.Close()

	out := []SolicitacaoPesquisador{}
	for rows.Next() {
		var s SolicitacaoPesquisador
		var data sql.NullString
		if err := rows.Scan(&s.ID, &s.UsuarioID, &s.NomeUsuario, &s.Instituicao, &s.Comprovante, &s.Status, &data); err != nil {
			return nil, falha.Interno("Erro ao listar solicitações", err)
		}
		s.DataCriacao = data.String
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, falha.Interno("Erro ao listar solicitações", err)
	}
	return out, nil
}

// Decidir promove o usuário primeiro e só depois fecha a solicitação; se algo
// falhar no meio, repetir a chamada é seguro.
func (r *RepositorioPrivilegiosSQL) Decidir(ctx context.Context, id int64, aprovar bool) error {
	var uid int64
	err := r.db.QueryRowContext(ctx,
		"SELECT usuario_id FROM solicitacoes_pesquisador WHERE id = ? AND status = 'pendente'", id).Scan(&uid)
	if errors.Is(err, sql.ErrNoRows) {
		return falha.NaoEncontrado("Solicitação pendente não encontrada")
	}
	if err != nil {
		return falha.Interno("Erro interno", err)
	}

	novo := "rejeitada"
	if aprovar {
		novo = "aprovada"
		if _, err := r.db.ExecContext(ctx, "UPDATE usuarios SET papel = ? WHERE id = ?", PapelAdmin, uid); err != nil {
			return falha.Interno("Erro ao elevar privilégio", err)
		}
	}
	if _, err := r.db.ExecContext(ctx, "UPDATE solicitacoes_pesquisador SET status = ? WHERE id = ?", novo, id); err != nil {
		return falha.Interno("Erro interno", err)
	}
	return nil
}

// Privilegios concentra as regras de elevação a administrador.
type Privilegios struct {
	base *Servico
	repo RepositorioPrivilegios
}

func NovoPrivilegios(base *Servico, repo RepositorioPrivilegios) *Privilegios {
	return &Privilegios{base: base, repo: repo}
}

func (p *Privilegios) Solicitar(ctx context.Context, cabecalho string, pedido PedidoPesquisador) error {
	u, _, err := p.base.Autenticar(ctx, cabecalho)
	if err != nil {
		return err
	}
	if u.Papel == PapelAdmin {
		return falha.Conflito("Você já é administrador")
	}
	pedido.Instituicao = strings.TrimSpace(pedido.Instituicao)
	pedido.Comprovante = strings.TrimSpace(pedido.Comprovante)
	if len(pedido.Instituicao) < 2 || len(pedido.Instituicao) > 120 ||
		len(pedido.Comprovante) < 5 || len(pedido.Comprovante) > 300 {
		return falha.Validacao("Informe a instituição e um comprovante (link do Lattes/ORCID ou e-mail institucional)")
	}
	return p.repo.CriarSolicitacao(ctx, u.ID, pedido)
}

func (p *Privilegios) Listar(ctx context.Context, status string) ([]SolicitacaoPesquisador, error) {
	if status == "" {
		status = "pendente"
	}
	if status != "pendente" && status != "aprovada" && status != "rejeitada" {
		return nil, falha.Validacao("status deve ser pendente, aprovada ou rejeitada")
	}
	return p.repo.ListarSolicitacoes(ctx, status)
}

func (p *Privilegios) Decidir(ctx context.Context, d DecisaoSolicitacao) error {
	if d.ID <= 0 {
		return falha.Validacao("id inválido")
	}
	return p.repo.Decidir(ctx, d.ID, d.Aprovar)
}
