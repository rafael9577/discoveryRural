// Package banco cuida da conexão com o Turso (libsql) e do esquema das tabelas.
package banco

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

// Abrir cria o pool de conexões (compartilhado por toda a aplicação).
func Abrir(dsn string) (*sql.DB, error) {
	return sql.Open("libsql", dsn)
}

var esquema = []string{
	`CREATE TABLE IF NOT EXISTS animais (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nome_popular TEXT NOT NULL,
		nome_cientifico TEXT,
		imagem BLOB,
		breve_descricao TEXT,
		estado_conservacao TEXT,
		habito TEXT,
		vocalizacao_postura TEXT,
		peconhento INTEGER NOT NULL,
		aviso_seguranca TEXT,
		protocolo_incidente TEXT,
		contatos_resgate TEXT,
		raridade INTEGER CHECK(raridade BETWEEN 1 AND 5),
		bitmap_id INTEGER DEFAULT 0
	)`,
	`CREATE TABLE IF NOT EXISTS relatos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		animal_id INTEGER NOT NULL,
		usuario_id INTEGER,
		status TEXT NOT NULL DEFAULT 'pendente',
		latitude REAL NOT NULL,
		longitude REAL NOT NULL,
		precisao REAL,
		local_nome TEXT,
		data_hora DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (animal_id) REFERENCES animais(id)
	)`,
	`CREATE TABLE IF NOT EXISTS usuarios (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nome_usuario TEXT NOT NULL UNIQUE COLLATE NOCASE,
		cpf TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL UNIQUE COLLATE NOCASE,
		senha_hash TEXT NOT NULL,
		data_criacao DATETIME DEFAULT CURRENT_TIMESTAMP,
		reputacao REAL NOT NULL DEFAULT 5 CHECK(reputacao BETWEEN 0 AND 10),
		xp INTEGER NOT NULL DEFAULT 0,
		nivel INTEGER NOT NULL DEFAULT 1
	)`,
	`CREATE TABLE IF NOT EXISTS sessoes (
		token_hash TEXT PRIMARY KEY,
		usuario_id INTEGER NOT NULL,
		expira_em INTEGER NOT NULL,
		FOREIGN KEY (usuario_id) REFERENCES usuarios(id)
	)`,
	`CREATE TABLE IF NOT EXISTS xp_transacoes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		usuario_id INTEGER NOT NULL,
		avistamento_id INTEGER NOT NULL,
		tipo TEXT NOT NULL CHECK (tipo IN ('REGISTRO', 'VALIDACAO', 'ESTORNO')),
		pontos INTEGER NOT NULL,
		motivo TEXT,
		criado_em DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (usuario_id) REFERENCES usuarios(id),
		UNIQUE (avistamento_id, tipo),
		CHECK ((tipo = 'ESTORNO' AND pontos < 0) OR (tipo <> 'ESTORNO' AND pontos > 0))
	)`,
	`CREATE INDEX IF NOT EXISTS idx_xp_transacoes_usuario ON xp_transacoes (usuario_id, id)`,
	`CREATE TABLE IF NOT EXISTS conquistas (
		codigo TEXT PRIMARY KEY,
		nome TEXT NOT NULL,
		descricao TEXT NOT NULL,
		icone TEXT NOT NULL DEFAULT ''
	)`,
	`CREATE TABLE IF NOT EXISTS usuario_conquistas (
		usuario_id INTEGER NOT NULL,
		conquista_codigo TEXT NOT NULL,
		desbloqueada_em DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		revogada_em DATETIME,
		PRIMARY KEY (usuario_id, conquista_codigo),
		FOREIGN KEY (usuario_id) REFERENCES usuarios(id),
		FOREIGN KEY (conquista_codigo) REFERENCES conquistas(codigo)
	)`,
	`CREATE TABLE IF NOT EXISTS solicitacoes_pesquisador (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		usuario_id INTEGER NOT NULL,
		instituicao TEXT NOT NULL,
		comprovante TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'pendente' CHECK (status IN ('pendente','aprovada','rejeitada')),
		data_criacao DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (usuario_id) REFERENCES usuarios(id)
	)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS ux_solic_pendente
		ON solicitacoes_pesquisador (usuario_id) WHERE status = 'pendente'`,
}

var backfillGamificacao = []string{
	`CREATE INDEX IF NOT EXISTS idx_relatos_usuario_status ON relatos (usuario_id, status)`,
	`INSERT INTO xp_transacoes (usuario_id, avistamento_id, tipo, pontos, motivo)
	 SELECT r.usuario_id, r.id, 'REGISTRO', 20, 'backfill'
	 FROM relatos r
	 WHERE r.usuario_id IS NOT NULL AND r.status <> 'reprovado'
	   AND NOT EXISTS (SELECT 1 FROM xp_transacoes x WHERE x.avistamento_id = r.id AND x.tipo = 'REGISTRO')`,
	`INSERT INTO xp_transacoes (usuario_id, avistamento_id, tipo, pontos, motivo)
	 SELECT r.usuario_id, r.id, 'VALIDACAO', 30, 'backfill'
	 FROM relatos r
	 WHERE r.usuario_id IS NOT NULL AND r.status = 'validado'
	   AND NOT EXISTS (SELECT 1 FROM xp_transacoes x WHERE x.avistamento_id = r.id AND x.tipo = 'VALIDACAO')`,
	`UPDATE usuarios
	 SET xp = COALESCE((SELECT SUM(pontos) FROM xp_transacoes x WHERE x.usuario_id = usuarios.id), 0)`,
	`UPDATE usuarios
	 SET nivel = CASE
	     WHEN xp >= 1000 THEN 5
	     WHEN xp >= 500  THEN 4
	     WHEN xp >= 250  THEN 3
	     WHEN xp >= 100  THEN 2
	     ELSE 1
	 END`,
}

// Migrar cria as tabelas e garante colunas de gamificação em bancos já existentes.
func Migrar(ctx context.Context, db *sql.DB) error {
	for i, ddl := range esquema {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("migração %d: %w", i+1, err)
		}
	}

	colunas := []struct {
		tabela, coluna, definicao string
	}{
		{"usuarios", "xp", "INTEGER NOT NULL DEFAULT 0"},
		{"usuarios", "nivel", "INTEGER NOT NULL DEFAULT 1"},
		{"usuarios", "papel", "TEXT NOT NULL DEFAULT 'usuario'"},
		{"relatos", "usuario_id", "INTEGER"},
		{"relatos", "status", "TEXT NOT NULL DEFAULT 'pendente'"},
	}
	for _, c := range colunas {
		if err := garantirColuna(ctx, db, c.tabela, c.coluna, c.definicao); err != nil {
			return err
		}
	}

	for i, sqlStmt := range backfillGamificacao {
		if _, err := db.ExecContext(ctx, sqlStmt); err != nil {
			return fmt.Errorf("backfill gamificação %d: %w", i+1, err)
		}
	}
	return nil
}

func garantirColuna(ctx context.Context, db *sql.DB, tabela, coluna, definicao string) error {
	rows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", tabela))
	if err != nil {
		return fmt.Errorf("inspecionar %s: %w", tabela, err)
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var nome, tipo string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &nome, &tipo, &notNull, &dflt, &pk); err != nil {
			return err
		}
		if nome == coluna {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", tabela, coluna, definicao))
	if err != nil {
		return fmt.Errorf("adicionar %s.%s: %w", tabela, coluna, err)
	}
	return nil
}
