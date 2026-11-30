package compartilhar

import (
	"context"
	"net/http"
	"strconv"

	"discoveryrural/internal/falha"
	"discoveryrural/internal/httpx"
	"discoveryrural/internal/limitador"
)

type Gerador interface {
	GerarImagem(ctx context.Context, avistamentoID int) ([]byte, error)
}

type Handler struct {
	gerador   Gerador
	limitador *limitador.Limitador
	ip        httpx.ExtratorIP
}

func NovoHandler(gerador Gerador, lim *limitador.Limitador, ip httpx.ExtratorIP) *Handler {
	return &Handler{gerador: gerador, limitador: lim, ip: ip}
}

func (h *Handler) Registrar(mux *http.ServeMux) {
	mux.HandleFunc("/api/avistamento/compartilhar", httpx.PermitirMetodos(h.imagem, http.MethodGet))
}

func (h *Handler) imagem(w http.ResponseWriter, r *http.Request) {
	if !h.limitador.Permitir(h.ip.De(r)) {
		httpx.EscreverFalha(w, falha.MuitasRequisicoes("Muitas imagens geradas em sequência, aguarde alguns segundos"))
		return
	}
	id, ok := httpx.InteiroPositivo(r.URL.Query().Get("id"))
	if !ok {
		httpx.EscreverFalha(w, falha.Validacao("id inválido ou ausente"))
		return
	}
	dados, err := h.gerador.GerarImagem(r.Context(), id)
	if err != nil {
		httpx.EscreverFalha(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Length", strconv.Itoa(len(dados)))
	w.Header().Set("Content-Disposition", `inline; filename="avistamento-`+strconv.Itoa(id)+`.jpg"`)
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Write(dados)
}
