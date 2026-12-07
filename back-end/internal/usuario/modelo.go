// Package usuario trata de cadastro, login, sessões e reputação.
package usuario

// UltimoAvistamento resume o registro mais recente feito pelo usuário.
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

// ResumoUsuario reúne XP, nível, quantidade de avistamentos e último registro.
type ResumoUsuario struct {
	XP                int                `json:"xp"`
	Nivel             int                `json:"nivel"`
	TotalAvistamentos int                `json:"total_avistamentos"`
	UltimoAvistamento *UltimoAvistamento `json:"ultimo_avistamento"`
}

// Usuario é a entidade exposta ao cliente (o CPF sai sempre mascarado).
type Usuario struct {
	ID                int64              `json:"id"`
	NomeUsuario       string             `json:"nome_usuario"`
	CPF               string             `json:"cpf"`
	Email             string             `json:"email"`
	DataCriacao       string             `json:"data_criacao"`
	Reputacao         float64            `json:"reputacao"`
	XP                int                `json:"xp"`
	Nivel             int                `json:"nivel"`
	Papel             string             `json:"papel"`
	TotalAvistamentos int                `json:"total_avistamentos"`
	UltimoAvistamento *UltimoAvistamento `json:"ultimo_avistamento,omitempty"`
}

// Cadastro é o corpo do registro.
type Cadastro struct {
	NomeUsuario string `json:"nome_usuario"`
	CPF         string `json:"cpf"`
	Email       string `json:"email"`
	Senha       string `json:"senha"`
}

// Credenciais é o corpo do login; Identificador é nome de usuário ou e-mail.
type Credenciais struct {
	Identificador string `json:"identificador"`
	Senha         string `json:"senha"`
}

// AjusteReputacao é o corpo (admin) para somar/subtrair reputação.
type AjusteReputacao struct {
	ID    int64   `json:"id"`
	Delta float64 `json:"delta"`
}

// Autenticado é a resposta de cadastro/login.
type Autenticado struct {
	Token         string          `json:"token"`
	Usuario       *Usuario        `json:"usuario"`
	ResumoUsuario []ResumoUsuario `json:"resumo_usuario"`
}

// NovoUsuario são os dados já validados e com senha em hash, prontos para gravar.
type NovoUsuario struct {
	NomeUsuario string
	CPF         string // somente dígitos
	Email       string
	SenhaHash   string
}
