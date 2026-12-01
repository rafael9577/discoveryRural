package avistamento

import (
	"context"
	"database/sql"
	"errors"

	"discoveryrural/internal/falha"
)

// Repositorio abstrai a persistência de avistamentos.
type Repositorio interface {
	BuscarPorID(ctx context.Context, id int) (*Avistamento, error)
	Inserir(ctx context.Context, n Novo) (int64, error)
	Linhas(ctx context.Context, animalID, limite int) ([]Linha, error)
	PontosPorAnimal(ctx context.Context, animalID, limite int) (map[int][]Ponto, error)
	ListarPorUsuario(ctx context.Context, usuarioID int64, limite, offset int) ([]RegistroUsuario, error)
}

// RepositorioSQL implementa Repositorio sobre database/sql.
type RepositorioSQL struct {
	db *sql.DB
}

func NovoRepositorioSQL(db *sql.DB) *RepositorioSQL { return &RepositorioSQL{db: db} }

func (r *RepositorioSQL) BuscarPorID(ctx context.Context, id int) (*Avistamento, error) {
	var a Avistamento
	var usuarioID sql.NullInt64
	var status sql.NullString
	var precisao sql.NullFloat64
	var local, dataHora sql.NullString
	err := r.db.QueryRowContext(ctx,
		"SELECT animal_id, usuario_id, COALESCE(status, 'pendente'), latitude, longitude, precisao, local_nome, data_hora FROM relatos WHERE id = ?", id,
	).Scan(&a.AnimalID, &usuarioID, &status, &a.Latitude, &a.Longitude, &precisao, &local, &dataHora)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, falha.NaoEncontrado("Avistamento não encontrado")
	}
	if err != nil {
		return nil, falha.Interno("Erro ao consultar avistamento", err)
	}
	a.ID = id
	a.Status = status.String
	a.LocalNome = local.String
	a.DataHora = dataHora.String
	if usuarioID.Valid {
		a.UsuarioID = &usuarioID.Int64
	}
	if precisao.Valid {
		a.Precisao = &precisao.Float64
	}
	return &a, nil
}

func (r *RepositorioSQL) Inserir(ctx context.Context, n Novo) (int64, error) {
	return inserirRelato(ctx, r.db, n)
}

type executorSQL interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func inserirRelato(ctx context.Context, q executorSQL, n Novo) (int64, error) {
	var usuarioID any
	if n.UsuarioID != nil && *n.UsuarioID > 0 {
		usuarioID = *n.UsuarioID
	}
	var precisao any
	if n.Precisao != nil {
		precisao = *n.Precisao
	}
	var local any
	if n.LocalNome != "" {
		local = n.LocalNome
	}
	res, err := q.ExecContext(ctx,
		"INSERT INTO relatos (animal_id, usuario_id, status, latitude, longitude, precisao, local_nome) VALUES (?, ?, 'pendente', ?, ?, ?, ?)",
		n.AnimalID, usuarioID, n.Latitude, n.Longitude, precisao, local,
	)
	if err != nil {
		return 0, falha.Interno("Erro ao salvar avistamento", err)
	}
	id, _ := res.LastInsertId()
	return id, nil
}

func (r *RepositorioSQL) Linhas(ctx context.Context, animalID, limite int) ([]Linha, error) {
	query := `
		SELECT a.id, r.longitude, r.latitude
		FROM animais a
		LEFT JOIN relatos r ON r.animal_id = a.id AND COALESCE(r.status, 'pendente') <> 'reprovado'`
	args := []any{}
	if animalID > 0 {
		query += " WHERE a.id = ?"
		args = append(args, animalID)
	}
	query += " ORDER BY a.id, r.id LIMIT ?"
	args = append(args, limite)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, falha.Interno("Erro ao consultar avistamentos", err)
	}
	defer rows.Close()

	linhas := []Linha{}
	for rows.Next() {
		var l Linha
		var lon, lat sql.NullFloat64
		if err := rows.Scan(&l.AnimalID, &lon, &lat); err != nil {
			return nil, falha.Interno("Erro ao consultar avistamentos", err)
		}
		if lon.Valid && lat.Valid {
			l.Ponto = &Ponto{Longitude: lon.Float64, Latitude: lat.Float64}
		}
		linhas = append(linhas, l)
	}
	if err := rows.Err(); err != nil {
		return nil, falha.Interno("Erro ao consultar avistamentos", err)
	}
	return linhas, nil
}

func (r *RepositorioSQL) PontosPorAnimal(ctx context.Context, animalID, limite int) (map[int][]Ponto, error) {
	query := "SELECT animal_id, longitude, latitude FROM relatos WHERE COALESCE(status, 'pendente') <> 'reprovado'"
	args := []any{}
	if animalID > 0 {
		query += " AND animal_id = ?"
		args = append(args, animalID)
	}
	query += " ORDER BY animal_id, id LIMIT ?"
	args = append(args, limite)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, falha.Interno("Erro ao consultar avistamentos", err)
	}
	defer rows.Close()

	pontos := map[int][]Ponto{}
	for rows.Next() {
		var id int
		var p Ponto
		if err := rows.Scan(&id, &p.Longitude, &p.Latitude); err != nil {
			return nil, falha.Interno("Erro ao consultar avistamentos", err)
		}
		pontos[id] = append(pontos[id], p)
	}
	if err := rows.Err(); err != nil {
		return nil, falha.Interno("Erro ao consultar avistamentos", err)
	}
	return pontos, nil
}

func (r *RepositorioSQL) ListarPorUsuario(ctx context.Context, usuarioID int64, limite, offset int) ([]RegistroUsuario, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT r.id, r.animal_id, a.nome_popular, COALESCE(r.status, 'pendente'),
		       r.local_nome, r.latitude, r.longitude, r.data_hora,
		       COALESCE((SELECT SUM(x.pontos) FROM xp_transacoes x
		                 WHERE x.avistamento_id = r.id AND x.usuario_id = r.usuario_id), 0)
		FROM relatos r JOIN animais a ON a.id = r.animal_id
		WHERE r.usuario_id = ?
		ORDER BY r.id DESC LIMIT ? OFFSET ?`, usuarioID, limite, offset)
	if err != nil {
		return nil, falha.Interno("Erro ao consultar histórico", err)
	}
	defer rows.Close()

	lista := []RegistroUsuario{}
	for rows.Next() {
		var x RegistroUsuario
		var local, data sql.NullString
		if err := rows.Scan(&x.ID, &x.AnimalID, &x.Animal, &x.Status, &local,
			&x.Latitude, &x.Longitude, &data, &x.XPGanho); err != nil {
			return nil, falha.Interno("Erro ao consultar histórico", err)
		}
		x.LocalNome, x.DataHora = local.String, data.String
		lista = append(lista, x)
	}
	if err := rows.Err(); err != nil {
		return nil, falha.Interno("Erro ao consultar histórico", err)
	}
	return lista, nil
}
