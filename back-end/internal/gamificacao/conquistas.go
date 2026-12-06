package gamificacao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"
)

type Evento string

const (
	EventoAvistamentoCriado     Evento = "avistamento_criado"
	EventoAvistamentoValidado   Evento = "avistamento_validado"
	EventoAvistamentoInvalidado Evento = "avistamento_invalidado"
)

type Regra interface {
	Gatilhos() []Evento
	Progresso(ctx context.Context, q DBTX, usuarioID int64) (atual, meta int, err error)
}

type Conquista struct {
	Codigo    string
	Nome      string
	Descricao string
	Icone     string
	Regra     Regra
}

type ConquistaInfo struct {
	Codigo    string `json:"codigo"`
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Icone     string `json:"icone"`
}

func (c Conquista) info() ConquistaInfo {
	return ConquistaInfo{Codigo: c.Codigo, Nome: c.Nome, Descricao: c.Descricao, Icone: c.Icone}
}

func (c Conquista) reageA(e Evento) bool {
	for _, g := range c.Regra.Gatilhos() {
		if g == e {
			return true
		}
	}
	return false
}

func CatalogoPadrao() []Conquista {
	naoReprovados := fmt.Sprintf(`status <> '%s'`, StatusReprovado)

	return []Conquista{
		{
			Codigo:    "primeiro_avistamento",
			Nome:      "Primeiro Avistamento",
			Descricao: "Realize o seu primeiro registro na plataforma.",
			Icone:     "binoculars",
			Regra: regraContagem{
				gatilhos: []Evento{EventoAvistamentoCriado, EventoAvistamentoInvalidado},
				meta:     1,
				query:    `SELECT COUNT(*) FROM relatos WHERE usuario_id = ? AND ` + naoReprovados,
			},
		},
		{
			Codigo:    "olhar_cientifico",
			Nome:      "Olhar Científico",
			Descricao: "Tenha 5 avistamentos validados por pesquisadores.",
			Icone:     "microscope",
			Regra: regraContagem{
				gatilhos: []Evento{EventoAvistamentoValidado, EventoAvistamentoInvalidado},
				meta:     5,
				query:    fmt.Sprintf(`SELECT COUNT(*) FROM relatos WHERE usuario_id = ? AND status = '%s'`, StatusValidado),
			},
		},
		{
			Codigo:    "catalogador_diverso",
			Nome:      "Catalogador Diverso",
			Descricao: "Registre 5 espécies diferentes.",
			Icone:     "paw",
			Regra: regraContagem{
				gatilhos: []Evento{EventoAvistamentoCriado, EventoAvistamentoInvalidado},
				meta:     5,
				query:    `SELECT COUNT(DISTINCT animal_id) FROM relatos WHERE usuario_id = ? AND animal_id > 0 AND ` + naoReprovados,
			},
		},
		{
			Codigo:    "explorador_frequente",
			Nome:      "Explorador Frequente",
			Descricao: "Registre avistamentos em 3 semanas consecutivas.",
			Icone:     "calendar",
			Regra:     regraSemanasConsecutivas{meta: 3},
		},
	}
}

type regraContagem struct {
	gatilhos []Evento
	meta     int
	query    string
}

func (r regraContagem) Gatilhos() []Evento { return r.gatilhos }

func (r regraContagem) Progresso(ctx context.Context, q DBTX, usuarioID int64) (int, int, error) {
	var n int
	if err := q.QueryRowContext(ctx, r.query, usuarioID).Scan(&n); err != nil {
		return 0, r.meta, err
	}
	return limitar(n, r.meta), r.meta, nil
}

type regraSemanasConsecutivas struct{ meta int }

func (regraSemanasConsecutivas) Gatilhos() []Evento {
	return []Evento{EventoAvistamentoCriado, EventoAvistamentoInvalidado}
}

func (r regraSemanasConsecutivas) Progresso(ctx context.Context, q DBTX, usuarioID int64) (int, int, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT DISTINCT DATE(data_hora) FROM relatos WHERE usuario_id = ? AND status <> ?`,
		usuarioID, StatusReprovado)
	if err != nil {
		return 0, r.meta, err
	}
	defer rows.Close()

	var datas []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return 0, r.meta, err
		}
		datas = append(datas, d)
	}
	if err := rows.Err(); err != nil {
		return 0, r.meta, err
	}
	return limitar(MaiorSequenciaSemanal(datas), r.meta), r.meta, nil
}

func MaiorSequenciaSemanal(datas []string) int {
	set := map[time.Time]struct{}{}
	for _, d := range datas {
		if len(d) < 10 {
			continue
		}
		t, err := time.Parse("2006-01-02", d[:10])
		if err != nil {
			continue
		}
		segunda := t.AddDate(0, 0, -((int(t.Weekday()) + 6) % 7))
		set[segunda] = struct{}{}
	}
	if len(set) == 0 {
		return 0
	}

	segundas := make([]time.Time, 0, len(set))
	for s := range set {
		segundas = append(segundas, s)
	}
	sort.Slice(segundas, func(i, j int) bool { return segundas[i].Before(segundas[j]) })

	maior, seq := 1, 1
	for i := 1; i < len(segundas); i++ {
		if segundas[i].Sub(segundas[i-1]) == 7*24*time.Hour {
			seq++
		} else {
			seq = 1
		}
		if seq > maior {
			maior = seq
		}
	}
	return maior
}

func limitar(n, max int) int {
	if n > max {
		return max
	}
	return n
}

type estadoConquista int

const (
	conquistaInexistente estadoConquista = iota
	conquistaAtiva
	conquistaRevogada
)

func (s *Servico) SincronizarCatalogo(ctx context.Context) error {
	for _, c := range s.catalogo {
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM conquistas WHERE codigo = ?`, c.Codigo).Scan(&n); err != nil {
			return err
		}
		var err error
		if n == 0 {
			_, err = s.db.ExecContext(ctx,
				`INSERT INTO conquistas (codigo, nome, descricao, icone) VALUES (?, ?, ?, ?)`,
				c.Codigo, c.Nome, c.Descricao, c.Icone)
		} else {
			_, err = s.db.ExecContext(ctx,
				`UPDATE conquistas SET nome = ?, descricao = ?, icone = ? WHERE codigo = ?`,
				c.Nome, c.Descricao, c.Icone, c.Codigo)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Servico) sincronizarConquistas(ctx context.Context, q DBTX, usuarioID int64, evento Evento) ([]ConquistaInfo, []string, error) {
	novas := []ConquistaInfo{}
	revogadas := []string{}

	for _, c := range s.catalogo {
		if !c.reageA(evento) {
			continue
		}
		atual, meta, err := c.Regra.Progresso(ctx, q, usuarioID)
		if err != nil {
			return nil, nil, fmt.Errorf("conquista %s: %w", c.Codigo, err)
		}
		cumprida := atual >= meta

		estado, err := estadoDaConquista(ctx, q, usuarioID, c.Codigo)
		if err != nil {
			return nil, nil, err
		}

		switch {
		case cumprida && estado != conquistaAtiva:
			if err := desbloquear(ctx, q, usuarioID, c.Codigo, estado); err != nil {
				return nil, nil, err
			}
			novas = append(novas, c.info())
		case !cumprida && estado == conquistaAtiva && evento == EventoAvistamentoInvalidado:
			if _, err := q.ExecContext(ctx,
				`UPDATE usuario_conquistas SET revogada_em = CURRENT_TIMESTAMP
				 WHERE usuario_id = ? AND conquista_codigo = ?`, usuarioID, c.Codigo); err != nil {
				return nil, nil, err
			}
			revogadas = append(revogadas, c.Codigo)
		}
	}
	return novas, revogadas, nil
}

func estadoDaConquista(ctx context.Context, q DBTX, usuarioID int64, codigo string) (estadoConquista, error) {
	var revogada sql.NullString
	err := q.QueryRowContext(ctx,
		`SELECT revogada_em FROM usuario_conquistas WHERE usuario_id = ? AND conquista_codigo = ?`,
		usuarioID, codigo).Scan(&revogada)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return conquistaInexistente, nil
	case err != nil:
		return conquistaInexistente, err
	case revogada.Valid:
		return conquistaRevogada, nil
	}
	return conquistaAtiva, nil
}

func desbloquear(ctx context.Context, q DBTX, usuarioID int64, codigo string, estado estadoConquista) error {
	if estado == conquistaRevogada {
		_, err := q.ExecContext(ctx,
			`UPDATE usuario_conquistas SET revogada_em = NULL, desbloqueada_em = CURRENT_TIMESTAMP
			 WHERE usuario_id = ? AND conquista_codigo = ?`, usuarioID, codigo)
		return err
	}
	_, err := q.ExecContext(ctx,
		`INSERT INTO usuario_conquistas (usuario_id, conquista_codigo) VALUES (?, ?)`, usuarioID, codigo)
	return err
}
