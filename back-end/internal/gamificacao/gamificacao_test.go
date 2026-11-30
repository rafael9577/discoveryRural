package gamificacao

import "testing"

func TestNivelParaXPFronteiras(t *testing.T) {
	casos := []struct {
		xp    int
		nivel int
		nome  string
	}{
		{0, 1, "Iniciante"},
		{99, 1, "Iniciante"},
		{100, 2, "Amador"},
		{249, 2, "Amador"},
		{250, 3, "Explorador"},
		{499, 3, "Explorador"},
		{500, 4, "Naturalista"},
		{999, 4, "Naturalista"},
		{1000, 5, "Guardião da Fauna"},
		{50000, 5, "Guardião da Fauna"},
	}
	for _, c := range casos {
		n := NivelParaXP(c.xp)
		if n.Numero != c.nivel || n.Nome != c.nome {
			t.Errorf("xp=%d: esperado nível %d (%s), obteve %d (%s)", c.xp, c.nivel, c.nome, n.Numero, n.Nome)
		}
	}
}

func TestRegrasDeXPDoEnunciado(t *testing.T) {
	if XPRegistro != 20 || XPValidacao != 30 || XPRegistro+XPValidacao != 50 {
		t.Fatalf("XP por registro/validação diferente do especificado: %d + %d", XPRegistro, XPValidacao)
	}
	if NivelParaXP(5*XPRegistro).Numero != 2 {
		t.Errorf("5 registros deveriam levar ao nível 2")
	}
}

func TestCalcularProgresso(t *testing.T) {
	p := CalcularProgresso(150)
	if p.Nivel.Numero != 2 || p.XPNoNivel != 50 || p.XPParaProximo != 150 || p.XPFaltante != 100 || p.Percentual != 33 {
		t.Errorf("progresso inesperado para 150 XP: %+v", p)
	}
	if p.Proximo == nil || p.Proximo.Numero != 3 {
		t.Errorf("próximo nível deveria ser o 3: %+v", p.Proximo)
	}

	max := CalcularProgresso(1200)
	if max.Proximo != nil || max.Percentual != 100 || max.XPFaltante != 0 {
		t.Errorf("nível máximo deveria ter 100%% e sem próximo: %+v", max)
	}

	if CalcularProgresso(-10).Nivel.Numero != 1 {
		t.Errorf("XP negativo deve ser tratado como 0")
	}
}

func TestMaiorSequenciaSemanal(t *testing.T) {
	casos := []struct {
		nome   string
		datas  []string
		espera int
	}{
		{"vazio", nil, 0},
		{"uma data", []string{"2026-11-10"}, 1},
		{"mesma semana duas vezes", []string{"2026-11-09", "2026-11-15"}, 1},
		{"três semanas seguidas", []string{"2026-11-02", "2026-11-09", "2026-11-16"}, 3},
		{"com lacuna", []string{"2026-11-02", "2026-11-16", "2026-11-23"}, 2},
		{"domingo e segunda são semanas diferentes", []string{"2026-11-08", "2026-11-09"}, 2},
		{"virada de ano", []string{"2026-12-28", "2027-01-04", "2027-01-11"}, 3},
		{"fora de ordem e repetidas", []string{"2026-11-16", "2026-11-02", "2026-11-09", "2026-11-09"}, 3},
		{"formato com hora", []string{"2026-11-02T00:00:00Z", "2026-11-09T00:00:00Z"}, 2},
		{"data inválida é ignorada", []string{"lixo", "2026-11-02"}, 1},
	}
	for _, c := range casos {
		if got := MaiorSequenciaSemanal(c.datas); got != c.espera {
			t.Errorf("%s: esperado %d, obteve %d", c.nome, c.espera, got)
		}
	}
}

func TestCatalogoPadraoTemAsQuatroConquistas(t *testing.T) {
	esperadas := map[string]bool{
		"primeiro_avistamento": false, "olhar_cientifico": false,
		"catalogador_diverso": false, "explorador_frequente": false,
	}
	for _, c := range CatalogoPadrao() {
		if _, ok := esperadas[c.Codigo]; !ok {
			t.Errorf("conquista inesperada: %s", c.Codigo)
		}
		esperadas[c.Codigo] = true
		if c.Regra == nil || len(c.Regra.Gatilhos()) == 0 {
			t.Errorf("%s: regra sem gatilhos nunca seria avaliada", c.Codigo)
		}
	}
	for codigo, achou := range esperadas {
		if !achou {
			t.Errorf("conquista ausente do catálogo: %s", codigo)
		}
	}
}
