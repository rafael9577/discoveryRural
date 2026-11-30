package compartilhar

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"discoveryrural/internal/falha"
	"discoveryrural/internal/httpx"
	"discoveryrural/internal/limitador"
)

type geradorFalso struct {
	dados []byte
	erro  error
	ids   []int
}

func (g *geradorFalso) GerarImagem(_ context.Context, id int) ([]byte, error) {
	g.ids = append(g.ids, id)
	return g.dados, g.erro
}

func novoMux(g Gerador, lim *limitador.Limitador) *http.ServeMux {
	mux := http.NewServeMux()
	NovoHandler(g, lim, httpx.ExtratorIP{}).Registrar(mux)
	return mux
}

func requisitar(mux *http.ServeMux, metodo, alvo string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(metodo, alvo, nil))
	return w
}

func TestHandlerDevolveJPEG(t *testing.T) {
	g := &geradorFalso{dados: []byte{0xFF, 0xD8, 0xFF, 0xE0, 1, 2, 3}}
	w := requisitar(novoMux(g, limitador.Novo(10, time.Minute)), http.MethodGet, "/api/avistamento/compartilhar?id=57")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "image/jpeg" {
		t.Errorf("Content-Type %q", ct)
	}
	if cd := w.Header().Get("Content-Disposition"); !strings.Contains(cd, "avistamento-57.jpg") {
		t.Errorf("Content-Disposition %q", cd)
	}
	if cl := w.Header().Get("Content-Length"); cl != "7" {
		t.Errorf("Content-Length %q", cl)
	}
	if w.Body.Len() != 7 || len(g.ids) != 1 || g.ids[0] != 57 {
		t.Errorf("corpo %d bytes, ids %v", w.Body.Len(), g.ids)
	}
}

func TestHandlerValidaID(t *testing.T) {
	g := &geradorFalso{}
	mux := novoMux(g, limitador.Novo(100, time.Minute))
	for _, alvo := range []string{
		"/api/avistamento/compartilhar",
		"/api/avistamento/compartilhar?id=abc",
		"/api/avistamento/compartilhar?id=0",
		"/api/avistamento/compartilhar?id=-3",
	} {
		w := requisitar(mux, http.MethodGet, alvo)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, esperado 400", alvo, w.Code)
		}
		if !strings.Contains(w.Body.String(), `"erro"`) {
			t.Errorf("%s: corpo %q deveria ser JSON de erro", alvo, w.Body.String())
		}
	}
	if len(g.ids) != 0 {
		t.Fatal("o gerador não deveria ser chamado com id inválido")
	}
}

func TestHandlerRepassaFalhas(t *testing.T) {
	casos := []struct {
		erro   error
		status int
	}{
		{falha.NaoEncontrado("Avistamento não encontrado"), http.StatusNotFound},
		{falha.Interno("Erro", nil), http.StatusInternalServerError},
	}
	for _, c := range casos {
		w := requisitar(novoMux(&geradorFalso{erro: c.erro}, limitador.Novo(10, time.Minute)), http.MethodGet, "/api/avistamento/compartilhar?id=1")
		if w.Code != c.status {
			t.Errorf("status %d, esperado %d", w.Code, c.status)
		}
	}
}

func TestHandlerSoAceitaGET(t *testing.T) {
	w := requisitar(novoMux(&geradorFalso{}, limitador.Novo(10, time.Minute)), http.MethodPost, "/api/avistamento/compartilhar?id=1")
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d, esperado 405", w.Code)
	}
}

func TestHandlerLimitaTaxa(t *testing.T) {
	mux := novoMux(&geradorFalso{dados: []byte("x")}, limitador.Novo(2, time.Minute))
	for i := 0; i < 2; i++ {
		if w := requisitar(mux, http.MethodGet, "/api/avistamento/compartilhar?id=1"); w.Code != http.StatusOK {
			t.Fatalf("requisição %d: status %d", i+1, w.Code)
		}
	}
	if w := requisitar(mux, http.MethodGet, "/api/avistamento/compartilhar?id=1"); w.Code != http.StatusTooManyRequests {
		t.Fatalf("status %d, esperado 429", w.Code)
	}
}
