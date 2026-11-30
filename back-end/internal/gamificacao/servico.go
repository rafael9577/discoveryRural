package gamificacao

import (
	"context"
	"database/sql"
	"errors"
)

const (
	XPRegistro  = 20
	XPValidacao = 30

	TipoRegistro  = "REGISTRO"
	TipoValidacao = "VALIDACAO"
	TipoEstorno   = "ESTORNO"

	StatusValidado  = "validado"
	StatusReprovado = "reprovado"
)

var (
	ErrUsuarioNaoEncontrado = errors.New("gamificacao: usuário não encontrado")
	ErrAvistamentoEstornado = errors.New("gamificacao: avistamento já foi estornado")
)

type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type Resultado struct {
	XPGanho                 int             `json:"xp_ganho"`
	XPTotal                 int             `json:"xp_total"`
	NivelAnterior           Nivel           `json:"nivel_anterior"`
	NivelAtual              Nivel           `json:"nivel_atual"`
	SubiuDeNivel            bool            `json:"subiu_de_nivel"`
	DesceuDeNivel           bool            `json:"desceu_de_nivel"`
	ConquistasDesbloqueadas []ConquistaInfo `json:"conquistas_desbloqueadas"`
	ConquistasRevogadas     []string        `json:"conquistas_revogadas"`
}

type Servico struct {
	db       *sql.DB
	catalogo []Conquista
}

func NovoServico(db *sql.DB, catalogo []Conquista) *Servico {
	return &Servico{db: db, catalogo: catalogo}
}

func (s *Servico) AoCriarAvistamento(ctx context.Context, tx *sql.Tx, usuarioID, avistamentoID int64) (*Resultado, error) {
	return s.aplicar(ctx, tx, usuarioID, EventoAvistamentoCriado, func() (int, error) {
		return conceder(ctx, tx, usuarioID, avistamentoID, TipoRegistro, XPRegistro)
	})
}

func (s *Servico) AoValidarAvistamento(ctx context.Context, tx *sql.Tx, usuarioID, avistamentoID int64) (*Resultado, error) {
	return s.aplicar(ctx, tx, usuarioID, EventoAvistamentoValidado, func() (int, error) {
		return conceder(ctx, tx, usuarioID, avistamentoID, TipoValidacao, XPValidacao)
	})
}

func (s *Servico) AoInvalidarAvistamento(ctx context.Context, tx *sql.Tx, usuarioID, avistamentoID int64, motivo string) (*Resultado, error) {
	return s.aplicar(ctx, tx, usuarioID, EventoAvistamentoInvalidado, func() (int, error) {
		return estornar(ctx, tx, usuarioID, avistamentoID, motivo)
	})
}

func (s *Servico) aplicar(ctx context.Context, q DBTX, usuarioID int64, evento Evento, operacao func() (int, error)) (*Resultado, error) {
	antes, err := xpAtual(ctx, q, usuarioID)
	if err != nil {
		return nil, err
	}

	delta, err := operacao()
	if err != nil {
		return nil, err
	}

	depois := antes
	if delta != 0 {
		if depois, err = somarXP(ctx, q, usuarioID, delta); err != nil {
			return nil, err
		}
	}

	novas, revogadas, err := s.sincronizarConquistas(ctx, q, usuarioID, evento)
	if err != nil {
		return nil, err
	}

	nAntes, nDepois := NivelParaXP(antes), NivelParaXP(depois)
	return &Resultado{
		XPGanho:                 depois - antes,
		XPTotal:                 depois,
		NivelAnterior:           nAntes,
		NivelAtual:              nDepois,
		SubiuDeNivel:            nDepois.Numero > nAntes.Numero,
		DesceuDeNivel:           nDepois.Numero < nAntes.Numero,
		ConquistasDesbloqueadas: novas,
		ConquistasRevogadas:     revogadas,
	}, nil
}

func xpAtual(ctx context.Context, q DBTX, usuarioID int64) (int, error) {
	var xp int
	err := q.QueryRowContext(ctx, `SELECT xp FROM usuarios WHERE id = ?`, usuarioID).Scan(&xp)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrUsuarioNaoEncontrado
	}
	return xp, err
}

func somarXP(ctx context.Context, q DBTX, usuarioID int64, delta int) (int, error) {
	if _, err := q.ExecContext(ctx, `UPDATE usuarios SET xp = xp + ? WHERE id = ?`, delta, usuarioID); err != nil {
		return 0, err
	}
	xp, err := xpAtual(ctx, q, usuarioID)
	if err != nil {
		return 0, err
	}
	if xp < 0 {
		xp = 0
	}
	_, err = q.ExecContext(ctx, `UPDATE usuarios SET xp = ?, nivel = ? WHERE id = ?`, xp, NivelParaXP(xp).Numero, usuarioID)
	return xp, err
}

func existeTransacao(ctx context.Context, q DBTX, avistamentoID int64, tipo string) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM xp_transacoes WHERE avistamento_id = ? AND tipo = ?`,
		avistamentoID, tipo).Scan(&n)
	return n > 0, err
}

func conceder(ctx context.Context, q DBTX, usuarioID, avistamentoID int64, tipo string, pontos int) (int, error) {
	if ja, err := existeTransacao(ctx, q, avistamentoID, tipo); err != nil || ja {
		return 0, err
	}
	if estornado, err := existeTransacao(ctx, q, avistamentoID, TipoEstorno); err != nil {
		return 0, err
	} else if estornado {
		return 0, ErrAvistamentoEstornado
	}
	_, err := q.ExecContext(ctx,
		`INSERT INTO xp_transacoes (usuario_id, avistamento_id, tipo, pontos) VALUES (?, ?, ?, ?)`,
		usuarioID, avistamentoID, tipo, pontos)
	if err != nil {
		return 0, err
	}
	return pontos, nil
}

func estornar(ctx context.Context, q DBTX, usuarioID, avistamentoID int64, motivo string) (int, error) {
	if ja, err := existeTransacao(ctx, q, avistamentoID, TipoEstorno); err != nil || ja {
		return 0, err
	}
	var soma int
	err := q.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(pontos), 0) FROM xp_transacoes WHERE avistamento_id = ? AND usuario_id = ?`,
		avistamentoID, usuarioID).Scan(&soma)
	if err != nil || soma <= 0 {
		return 0, err
	}
	_, err = q.ExecContext(ctx,
		`INSERT INTO xp_transacoes (usuario_id, avistamento_id, tipo, pontos, motivo) VALUES (?, ?, ?, ?, ?)`,
		usuarioID, avistamentoID, TipoEstorno, -soma, motivo)
	if err != nil {
		return 0, err
	}
	return -soma, nil
}

func (s *Servico) Reconciliar(ctx context.Context, usuarioID int64) (int, error) {
	var soma int
	err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(pontos), 0) FROM xp_transacoes WHERE usuario_id = ?`, usuarioID).Scan(&soma)
	if err != nil {
		return 0, err
	}
	if soma < 0 {
		soma = 0
	}
	_, err = s.db.ExecContext(ctx, `UPDATE usuarios SET xp = ?, nivel = ? WHERE id = ?`,
		soma, NivelParaXP(soma).Numero, usuarioID)
	return soma, err
}
