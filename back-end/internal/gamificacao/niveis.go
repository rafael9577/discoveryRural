package gamificacao

// Nivel descreve uma faixa de XP.
type Nivel struct {
	Numero   int    `json:"numero"`
	Nome     string `json:"nome"`
	XPMinimo int    `json:"xp_minimo"`
}

// Niveis deve estar em ordem crescente de XPMinimo.
var Niveis = []Nivel{
	{Numero: 1, Nome: "Iniciante", XPMinimo: 0},
	{Numero: 2, Nome: "Amador", XPMinimo: 100},
	{Numero: 3, Nome: "Explorador", XPMinimo: 250},
	{Numero: 4, Nome: "Naturalista", XPMinimo: 500},
	{Numero: 5, Nome: "Guardião da Fauna", XPMinimo: 1000},
}

// NivelParaXP devolve o nível correspondente ao XP total.
func NivelParaXP(xp int) Nivel {
	atual := Niveis[0]
	for _, n := range Niveis {
		if xp >= n.XPMinimo {
			atual = n
		}
	}
	return atual
}

// ProgressoNivel é o que a barra de progresso do perfil precisa.
type ProgressoNivel struct {
	Nivel         Nivel  `json:"nivel"`
	Proximo       *Nivel `json:"proximo,omitempty"`
	XPNoNivel     int    `json:"xp_no_nivel"`
	XPParaProximo int    `json:"xp_para_proximo"`
	XPFaltante    int    `json:"xp_faltante"`
	Percentual    int    `json:"percentual"`
}

// CalcularProgresso calcula a posição do usuário dentro do nível atual.
func CalcularProgresso(xp int) ProgressoNivel {
	if xp < 0 {
		xp = 0
	}
	atual := NivelParaXP(xp)
	p := ProgressoNivel{Nivel: atual, XPNoNivel: xp - atual.XPMinimo}

	for i := range Niveis {
		if Niveis[i].Numero == atual.Numero+1 {
			prox := Niveis[i]
			p.Proximo = &prox
			break
		}
	}
	if p.Proximo == nil {
		p.Percentual = 100
		return p
	}

	faixa := p.Proximo.XPMinimo - atual.XPMinimo
	p.XPParaProximo = faixa
	p.XPFaltante = p.Proximo.XPMinimo - xp
	p.Percentual = p.XPNoNivel * 100 / faixa
	return p
}
