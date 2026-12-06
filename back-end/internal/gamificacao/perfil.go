package gamificacao

import (
	"context"
	"encoding/json"
	"net/http"
)

type ConquistaStatus struct {
	ConquistaInfo
	Desbloqueada   bool    `json:"desbloqueada"`
	DesbloqueadaEm *string `json:"desbloqueada_em,omitempty"`
	Atual          int     `json:"atual"`
	Meta           int     `json:"meta"`
}

type TransacaoXP struct {
	ID            int64  `json:"id"`
	AvistamentoID int64  `json:"avistamento_id"`
	Tipo          string `json:"tipo"`
	Pontos        int    `json:"pontos"`
	Motivo        string `json:"motivo,omitempty"`
	CriadoEm      string `json:"criado_em"`
}

type PerfilGamificacao struct {
	XP         int               `json:"xp"`
	Progresso  ProgressoNivel    `json:"progresso"`
	Conquistas []ConquistaStatus `json:"conquistas"`
	Historico  []TransacaoXP     `json:"historico"`
}

func (s *Servico) Perfil(ctx context.Context, usuarioID int64) (*PerfilGamificacao, error) {
	xp, err := xpAtual(ctx, s.db, usuarioID)
	if err != nil {
		return nil, err
	}

	ativas := map[string]string{}
	rows, err := s.db.QueryContext(ctx,
		`SELECT conquista_codigo, desbloqueada_em FROM usuario_conquistas
		 WHERE usuario_id = ? AND revogada_em IS NULL`, usuarioID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var codigo, em string
		if err := rows.Scan(&codigo, &em); err != nil {
			rows.Close()
			return nil, err
		}
		ativas[codigo] = em
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	conquistas := make([]ConquistaStatus, 0, len(s.catalogo))
	for _, c := range s.catalogo {
		atual, meta, err := c.Regra.Progresso(ctx, s.db, usuarioID)
		if err != nil {
			return nil, err
		}
		st := ConquistaStatus{ConquistaInfo: c.info(), Atual: atual, Meta: meta}
		if em, ok := ativas[c.Codigo]; ok {
			st.Desbloqueada = true
			st.DesbloqueadaEm = &em
		}
		conquistas = append(conquistas, st)
	}

	historico := []TransacaoXP{}
	rows, err = s.db.QueryContext(ctx,
		`SELECT id, avistamento_id, tipo, pontos, COALESCE(motivo, ''), criado_em
		 FROM xp_transacoes WHERE usuario_id = ? ORDER BY id DESC LIMIT 20`, usuarioID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var t TransacaoXP
		if err := rows.Scan(&t.ID, &t.AvistamentoID, &t.Tipo, &t.Pontos, &t.Motivo, &t.CriadoEm); err != nil {
			return nil, err
		}
		historico = append(historico, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &PerfilGamificacao{
		XP:         xp,
		Progresso:  CalcularProgresso(xp),
		Conquistas: conquistas,
		Historico:  historico,
	}, nil
}

func (s *Servico) HandlerPerfil(usuarioID func(*http.Request) (int64, bool)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"erro":"método não permitido"}`, http.StatusMethodNotAllowed)
			return
		}
		id, ok := usuarioID(r)
		if !ok {
			http.Error(w, `{"erro":"não autenticado"}`, http.StatusUnauthorized)
			return
		}
		perfil, err := s.Perfil(r.Context(), id)
		if err != nil {
			http.Error(w, `{"erro":"erro interno"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(perfil)
	}
}
