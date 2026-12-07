package avistamento

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"discoveryrural/internal/falha"
	"discoveryrural/internal/gamificacao"
)

const maxLocalNome = 120

type VerificadorAnimal interface {
	Existe(ctx context.Context, id int) (bool, error)
}

type Servico struct {
	repo    Repositorio
	animais VerificadorAnimal
	db      *sql.DB
	gam     *gamificacao.Servico
}

func NovoServico(repo Repositorio, animais VerificadorAnimal) *Servico {
	return &Servico{repo: repo, animais: animais}
}

// ConfigurarGamificacao ativa o ganho/estorno transacional de XP e conquistas.
func (s *Servico) ConfigurarGamificacao(db *sql.DB, gam *gamificacao.Servico) {
	s.db = db
	s.gam = gam
}

func (s *Servico) Buscar(ctx context.Context, id int) (*Avistamento, error) {
	return s.repo.BuscarPorID(ctx, id)
}

func (s *Servico) ResumoUltimo(ctx context.Context, usuarioID *int64) (*ResumoAvistamentos, error) {
	return s.repo.UltimoEResumo(ctx, usuarioID)
}

func (s *Servico) Registrar(ctx context.Context, in Entrada) (*Criado, error) {
	novo, err := validar(in)
	if err != nil {
		return nil, err
	}

	existe, err := s.animais.Existe(ctx, novo.AnimalID)
	if err != nil {
		return nil, falha.Interno("Erro ao salvar avistamento", err)
	}
	if !existe {
		return nil, falha.NaoEncontrado("Animal não encontrado")
	}

	if s.db != nil && s.gam != nil && novo.UsuarioID != nil && *novo.UsuarioID > 0 {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return nil, falha.Interno("Erro ao iniciar transação", err)
		}
		defer tx.Rollback()

		id, err := inserirRelato(ctx, tx, novo)
		if err != nil {
			return nil, err
		}

		resGam, err := s.gam.AoCriarAvistamento(ctx, tx, *novo.UsuarioID, id)
		if err != nil {
			if errors.Is(err, gamificacao.ErrUsuarioNaoEncontrado) {
				return nil, falha.NaoEncontrado("Usuário não encontrado")
			}
			return nil, falha.Interno("Erro ao contabilizar XP", err)
		}

		if err := tx.Commit(); err != nil {
			return nil, falha.Interno("Erro ao confirmar avistamento", err)
		}
		return &Criado{ID: id, AnimalID: novo.AnimalID, Gamificacao: resGam}, nil
	}

	id, err := s.repo.Inserir(ctx, novo)
	if err != nil {
		return nil, err
	}
	return &Criado{ID: id, AnimalID: novo.AnimalID}, nil
}

// Validar marca um relato como validado pelo pesquisador e concede +30 XP extras.
func (s *Servico) Validar(ctx context.Context, avistamentoID, moderadorID int64) (*ResultadoValidacao, error) {
	if avistamentoID <= 0 {
		return nil, falha.Validacao("id inválido")
	}
	if s.db == nil {
		return nil, falha.Interno("Banco não configurado", nil)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, falha.Interno("Erro ao iniciar transação", err)
	}
	defer tx.Rollback()

	var usuarioID sql.NullInt64
	var status string
	err = tx.QueryRowContext(ctx, `SELECT usuario_id, COALESCE(status, 'pendente') FROM relatos WHERE id = ?`, avistamentoID).
		Scan(&usuarioID, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, falha.NaoEncontrado("Avistamento não encontrado")
	}
	if err != nil {
		return nil, falha.Interno("Erro ao consultar avistamento", err)
	}
	if status == gamificacao.StatusReprovado {
		if moderadorID > 0 && usuarioID.Valid && usuarioID.Int64 == moderadorID {
			return nil, falha.Validacao("Você não pode moderar o seu próprio avistamento")
		}
		return nil, falha.Validacao("Avistamento já foi reprovado e estornado")
	}

	if _, err := tx.ExecContext(ctx, `UPDATE relatos SET status = ? WHERE id = ?`, gamificacao.StatusValidado, avistamentoID); err != nil {
		return nil, falha.Interno("Erro ao validar avistamento", err)
	}

	var resGam *gamificacao.Resultado
	if s.gam != nil && usuarioID.Valid && usuarioID.Int64 > 0 {
		resGam, err = s.gam.AoValidarAvistamento(ctx, tx, usuarioID.Int64, avistamentoID)
		if err != nil {
			if errors.Is(err, gamificacao.ErrAvistamentoEstornado) {
				return nil, falha.Validacao("Avistamento já foi estornado")
			}
			return nil, falha.Interno("Erro ao conceder bônus de validação", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, falha.Interno("Erro ao confirmar validação", err)
	}
	return &ResultadoValidacao{ID: avistamentoID, Status: gamificacao.StatusValidado, Gamificacao: resGam}, nil
}

// Reprovar marca um relato como reprovado e estorna o XP obtido por ele.
func (s *Servico) Reprovar(ctx context.Context, avistamentoID int64, motivo string, moderadorID int64) (*ResultadoValidacao, error) {
	if avistamentoID <= 0 {
		return nil, falha.Validacao("id inválido")
	}
	if s.db == nil {
		return nil, falha.Interno("Banco não configurado", nil)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, falha.Interno("Erro ao iniciar transação", err)
	}
	defer tx.Rollback()

	var usuarioID sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT usuario_id FROM relatos WHERE id = ?`, avistamentoID).Scan(&usuarioID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, falha.NaoEncontrado("Avistamento não encontrado")
	}
	if err != nil {
		return nil, falha.Interno("Erro ao consultar avistamento", err)
	}

	if moderadorID > 0 && usuarioID.Valid && usuarioID.Int64 == moderadorID {
		return nil, falha.Validacao("Você não pode moderar o seu próprio avistamento")
	}

	if _, err := tx.ExecContext(ctx, `UPDATE relatos SET status = ? WHERE id = ?`, gamificacao.StatusReprovado, avistamentoID); err != nil {
		return nil, falha.Interno("Erro ao reprovar avistamento", err)
	}

	var resGam *gamificacao.Resultado
	if s.gam != nil && usuarioID.Valid && usuarioID.Int64 > 0 {
		resGam, err = s.gam.AoInvalidarAvistamento(ctx, tx, usuarioID.Int64, avistamentoID, strings.TrimSpace(motivo))
		if err != nil {
			return nil, falha.Interno("Erro ao estornar XP", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, falha.Interno("Erro ao confirmar reprovação", err)
	}
	return &ResultadoValidacao{ID: avistamentoID, Status: gamificacao.StatusReprovado, Gamificacao: resGam}, nil
}

func (s *Servico) Agrupar(ctx context.Context, animalID int) ([]Grupo, error) {
	linhas, err := s.repo.Linhas(ctx, animalID, LimitePontos)
	if err != nil {
		return nil, err
	}
	grupos := agrupar(linhas)
	if animalID > 0 && len(grupos) == 0 {
		return nil, falha.NaoEncontrado("Animal não encontrado")
	}
	return grupos, nil
}

func (s *Servico) PontosPorAnimal(ctx context.Context, animalID, limite int) (map[int][]Ponto, error) {
	return s.repo.PontosPorAnimal(ctx, animalID, limite)
}

func agrupar(linhas []Linha) []Grupo {
	grupos := []Grupo{}
	indice := map[int]int{}
	for _, l := range linhas {
		i, ok := indice[l.AnimalID]
		if !ok {
			grupos = append(grupos, Grupo{AnimalID: l.AnimalID, Avistamentos: [][2]float64{}})
			i = len(grupos) - 1
			indice[l.AnimalID] = i
		}
		if l.Ponto != nil {
			grupos[i].Avistamentos = append(grupos[i].Avistamentos, [2]float64{l.Ponto.Longitude, l.Ponto.Latitude})
		}
	}
	return grupos
}

func validar(in Entrada) (Novo, error) {
	if in.AnimalID <= 0 {
		return Novo{}, falha.Validacao("animal_id obrigatório")
	}
	if in.Latitude == nil || in.Longitude == nil {
		return Novo{}, falha.Validacao("latitude e longitude obrigatórias")
	}
	lat, lon := *in.Latitude, *in.Longitude
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return Novo{}, falha.Validacao("coordenadas fora do intervalo válido")
	}
	if in.Precisao != nil && (*in.Precisao < 0 || *in.Precisao > 100000) {
		return Novo{}, falha.Validacao("precisão inválida")
	}

	local := strings.TrimSpace(in.LocalNome)
	if r := []rune(local); len(r) > maxLocalNome {
		local = string(r[:maxLocalNome])
	}
	return Novo{
		AnimalID:  in.AnimalID,
		UsuarioID: in.UsuarioID,
		Latitude:  lat,
		Longitude: lon,
		Precisao:  in.Precisao,
		LocalNome: local,
	}, nil
}

func (s *Servico) ListarPorUsuario(ctx context.Context, usuarioID int64, limite, offset int) ([]RegistroUsuario, error) {
	return s.repo.ListarPorUsuario(ctx, usuarioID, limite, offset)
}
