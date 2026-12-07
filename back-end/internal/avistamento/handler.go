package avistamento

import (
	"net/http"

	"discoveryrural/internal/falha"
	"discoveryrural/internal/httpx"
	"discoveryrural/internal/limitador"
)

type Handler struct {
	servico    *Servico
	limitador  *limitador.Limitador
	ip         httpx.ExtratorIP
	admin      *httpx.Admin
	autenticar func(*http.Request) (int64, bool)
}

func NovoHandler(servico *Servico, lim *limitador.Limitador, ip httpx.ExtratorIP) *Handler {
	return &Handler{servico: servico, limitador: lim, ip: ip}
}

// ConfigurarGamificacao conecta autenticação de usuário e autorização de pesquisador/admin.
func (h *Handler) ConfigurarGamificacao(admin *httpx.Admin, autenticar func(*http.Request) (int64, bool)) {
	h.admin = admin
	h.autenticar = autenticar
}

func (h *Handler) Registrar(mux *http.ServeMux) {
	mux.HandleFunc("/api/avistamento", httpx.PermitirMetodos(h.avistamento, http.MethodGet, http.MethodPost))
	mux.HandleFunc("/api/avistamento/ultimo", httpx.PermitirMetodos(h.ultimo, http.MethodGet))
	mux.HandleFunc("/api/avistamentos", httpx.PermitirMetodos(h.listar, http.MethodGet))
	if h.admin != nil {
		mux.HandleFunc("/api/avistamento/validar", httpx.PermitirMetodos(h.admin.Exigir(h.validar), http.MethodPost))
		mux.HandleFunc("/api/avistamento/reprovar", httpx.PermitirMetodos(h.admin.Exigir(h.reprovar), http.MethodPost))
	}
}

func (h *Handler) avistamento(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		h.registrar(w, r)
		return
	}
	h.buscar(w, r)
}

func (h *Handler) ultimo(w http.ResponseWriter, r *http.Request) {
	var uidPtr *int64
	if h.autenticar != nil && r.URL.Query().Get("geral") != "true" {
		if uid, ok := h.autenticar(r); ok && uid > 0 {
			uidPtr = &uid
		}
	}
	resumo, err := h.servico.ResumoUltimo(r.Context(), uidPtr)
	if err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	httpx.EscreverJSON(w, http.StatusOK, resumo)
}

func (h *Handler) buscar(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.InteiroPositivo(r.URL.Query().Get("id"))
	if !ok {
		httpx.EscreverFalha(w, falha.Validacao("id inválido ou ausente"))
		return
	}
	a, err := h.servico.Buscar(r.Context(), id)
	if err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	httpx.EscreverJSON(w, http.StatusOK, a)
}

func (h *Handler) registrar(w http.ResponseWriter, r *http.Request) {
	if !h.limitador.Permitir(h.ip.De(r)) {
		httpx.EscreverFalha(w, falha.MuitasRequisicoes("Muitos avistamentos seguidos, aguarde alguns segundos"))
		return
	}
	var in Entrada
	if err := httpx.LerJSON(w, r, &in); err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	in.UsuarioID = nil
	if h.autenticar != nil {
		if uid, ok := h.autenticar(r); ok && uid > 0 {
			in.UsuarioID = &uid
		}
	}
	criado, err := h.servico.Registrar(r.Context(), in)
	if err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	httpx.EscreverJSON(w, http.StatusCreated, criado)
}

func (h *Handler) validar(w http.ResponseWriter, r *http.Request) {
	var in ValidacaoEntrada
	if err := httpx.LerJSON(w, r, &in); err != nil {
		httpx.EscreverFalha(w, err)
		return
	}

	var moderador int64
	if h.autenticar != nil {
		moderador, _ = h.autenticar(r)
	}

	res, err := h.servico.Validar(r.Context(), in.ID, moderador)
	if err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	httpx.EscreverJSON(w, http.StatusOK, res)
}

func (h *Handler) reprovar(w http.ResponseWriter, r *http.Request) {
	var in ValidacaoEntrada
	if err := httpx.LerJSON(w, r, &in); err != nil {
		httpx.EscreverFalha(w, err)
		return
	}

	var moderador int64
	if h.autenticar != nil {
		moderador, _ = h.autenticar(r) // 0 quando a chamada veio só pela ADMIN_KEY
	}

	res, err := h.servico.Reprovar(r.Context(), in.ID, in.Motivo, moderador)
	if err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	httpx.EscreverJSON(w, http.StatusOK, res)
}

func (h *Handler) listar(w http.ResponseWriter, r *http.Request) {
	animalID := 0
	if v := r.URL.Query().Get("animal_id"); v != "" {
		n, ok := httpx.InteiroPositivo(v)
		if !ok {
			httpx.EscreverFalha(w, falha.Validacao("animal_id inválido"))
			return
		}
		animalID = n
	}
	grupos, err := h.servico.Agrupar(r.Context(), animalID)
	if err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	httpx.EscreverJSON(w, http.StatusOK, grupos)
}
