package httpx

import (
	"crypto/subtle"
	"net/http"

	"discoveryrural/internal/falha"
)

// CabecalhoAdmin é o cabeçalho com a chave de administrador.
const CabecalhoAdmin = "X-Admin-Key"

// Admin autoriza por chave de administrador ou por sessão de usuário com papel admin.
type Admin struct {
	chave string
	// ViaSessao (opcional): true se a requisição vem de um usuário logado com
	// papel de administrador. Definido no main, evitando import circular.
	ViaSessao func(r *http.Request) bool
}

func NovoAdmin(chave string) *Admin { return &Admin{chave: chave} }

// Validar compara a chave candidata em tempo constante.
func (a *Admin) Validar(candidata string) error {
	if a.chave == "" || subtle.ConstantTimeCompare([]byte(candidata), []byte(a.chave)) != 1 {
		return falha.NaoAutorizado("Não autorizado")
	}
	return nil
}

// Permitir autoriza por sessão de admin ou pela chave candidata.
func (a *Admin) Permitir(r *http.Request, chaveCandidata string) error {
	if a.ViaSessao != nil && a.ViaSessao(r) {
		return nil
	}
	return a.Validar(chaveCandidata)
}

// Exigir é um middleware que só deixa passar admin (por sessão ou por X-Admin-Key válida).
func (a *Admin) Exigir(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := a.Permitir(r, r.Header.Get(CabecalhoAdmin)); err != nil {
			EscreverFalha(w, err)
			return
		}
		next(w, r)
	}
}