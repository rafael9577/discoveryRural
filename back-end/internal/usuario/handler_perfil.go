package usuario

import (
	"context"
	"net/http"
	"strconv"

	"discoveryrural/internal/falha"
	"discoveryrural/internal/httpx"
)

type FontePerfil func(ctx context.Context, usuarioID int64) (any, error)
type FonteHistorico func(ctx context.Context, usuarioID int64, limite, offset int) (any, error)

type HandlerPerfil struct {
	base  *Servico
	priv  *Privilegios
	admin *httpx.Admin
	gam   FontePerfil
	hist  FonteHistorico
}

func NovoHandlerPerfil(base *Servico, priv *Privilegios, admin *httpx.Admin, gam FontePerfil, hist FonteHistorico) *HandlerPerfil {
	return &HandlerPerfil{base: base, priv: priv, admin: admin, gam: gam, hist: hist}
}

func (h *HandlerPerfil) Registrar(mux *http.ServeMux) {
	mux.HandleFunc("/api/users/me/perfil", httpx.PermitirMetodos(h.perfil, http.MethodGet))
	mux.HandleFunc("/api/users/me/solicitar-pesquisador", httpx.PermitirMetodos(h.solicitar, http.MethodPost))
	mux.HandleFunc("/api/admin/solicitacoes", httpx.PermitirMetodos(h.admin.Exigir(h.listar), http.MethodGet))
	mux.HandleFunc("/api/admin/solicitacoes/decidir", httpx.PermitirMetodos(h.admin.Exigir(h.decidir), http.MethodPost))
}

func (h *HandlerPerfil) perfil(w http.ResponseWriter, r *http.Request) {
	u, _, err := h.base.Autenticar(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	limite, _ := strconv.Atoi(r.URL.Query().Get("limite"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limite <= 0 || limite > 100 {
		limite = 20
	}
	if offset < 0 {
		offset = 0
	}

	gam, err := h.gam(r.Context(), u.ID)
	if err != nil {
		httpx.EscreverFalha(w, falha.Interno("Erro ao montar perfil", err))
		return
	}
	hist, err := h.hist(r.Context(), u.ID, limite, offset)
	if err != nil {
		httpx.EscreverFalha(w, falha.Interno("Erro ao montar perfil", err))
		return
	}
	httpx.EscreverJSON(w, http.StatusOK, map[string]any{
		"usuario":      u,
		"gamificacao":  gam,
		"avistamentos": hist,
	})
}

func (h *HandlerPerfil) solicitar(w http.ResponseWriter, r *http.Request) {
	var in PedidoPesquisador
	if err := httpx.LerJSON(w, r, &in); err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	if err := h.priv.Solicitar(r.Context(), r.Header.Get("Authorization"), in); err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	httpx.EscreverJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

func (h *HandlerPerfil) listar(w http.ResponseWriter, r *http.Request) {
	lista, err := h.priv.Listar(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	httpx.EscreverJSON(w, http.StatusOK, lista)
}

func (h *HandlerPerfil) decidir(w http.ResponseWriter, r *http.Request) {
	var in DecisaoSolicitacao
	if err := httpx.LerJSON(w, r, &in); err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	if err := h.priv.Decidir(r.Context(), in); err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	httpx.EscreverJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
