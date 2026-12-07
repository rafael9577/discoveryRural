// Package avistamento trata dos relatos de avistamento de animais.
package avistamento

import "discoveryrural/internal/gamificacao"

// LimitePontos é o máximo de linhas retornadas nas consultas de pontos.
const LimitePontos = 1000

// RegistroUsuario é uma linha do histórico de avistamentos de um usuário.
type RegistroUsuario struct {
	ID        int64   `json:"id"`
	AnimalID  int     `json:"animal_id"`
	Animal    string  `json:"animal"`
	Status    string  `json:"status"`
	LocalNome string  `json:"local_nome"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	DataHora  string  `json:"data_hora"`
	XPGanho   int     `json:"xp_ganho"`
}

// Ponto é uma coordenada de avistamento.
type Ponto struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
}

// Avistamento é um relato completo.
type Avistamento struct {
	ID        int      `json:"id"`
	AnimalID  int      `json:"animal_id"`
	UsuarioID *int64   `json:"usuario_id,omitempty"`
	Status    string   `json:"status"`
	Latitude  float64  `json:"latitude"`
	Longitude float64  `json:"longitude"`
	Precisao  *float64 `json:"precisao"`
	LocalNome string   `json:"local_nome"`
	DataHora  string   `json:"data_hora"`
}

// UltimoAvistamento representa o relato mais recente com o nome do animal.
type UltimoAvistamento struct {
	ID         int      `json:"id"`
	AnimalID   int      `json:"animal_id"`
	NomeAnimal string   `json:"nome_animal"`
	Status     string   `json:"status"`
	Latitude   float64  `json:"latitude"`
	Longitude  float64  `json:"longitude"`
	Precisao   *float64 `json:"precisao,omitempty"`
	LocalNome  string   `json:"local_nome"`
	DataHora   string   `json:"data_hora"`
}

// ResumoAvistamentos reúne o total de relatos válidos e o último registro.
type ResumoAvistamentos struct {
	TotalAvistamentos int                `json:"total_avistamentos"`
	UltimoAvistamento *UltimoAvistamento `json:"ultimo_avistamento"`
}

// Entrada é o corpo aceito no registro de um novo avistamento.
type Entrada struct {
	AnimalID  int      `json:"animal_id"`
	UsuarioID *int64   `json:"usuario_id,omitempty"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	Precisao  *float64 `json:"precisao"`
	LocalNome string   `json:"local_nome"`
}

// Novo é um avistamento já validado, pronto para ser persistido.
type Novo struct {
	AnimalID  int
	UsuarioID *int64
	Latitude  float64
	Longitude float64
	Precisao  *float64
	LocalNome string // vazio => NULL
}

// Criado é a resposta do registro.
type Criado struct {
	ID          int64                  `json:"id"`
	AnimalID    int                    `json:"animal_id"`
	Gamificacao *gamificacao.Resultado `json:"gamificacao,omitempty"`
}

// ValidacaoEntrada é o corpo usado por pesquisadores/admins para validar ou reprovar um avistamento.
type ValidacaoEntrada struct {
	ID     int64  `json:"id"`
	Motivo string `json:"motivo,omitempty"`
}

// ResultadoValidacao devolve o novo status e o impacto de XP/conquistas.
type ResultadoValidacao struct {
	ID          int64                  `json:"id"`
	Status      string                 `json:"status"`
	Gamificacao *gamificacao.Resultado `json:"gamificacao,omitempty"`
}

// Grupo reúne os pontos [longitude, latitude] de um animal.
type Grupo struct {
	AnimalID     int          `json:"animal_id"`
	Avistamentos [][2]float64 `json:"avistamentos"`
}

// Linha é uma linha do LEFT JOIN animais x relatos (Ponto nil = sem relatos).
type Linha struct {
	AnimalID int
	Ponto    *Ponto
}
