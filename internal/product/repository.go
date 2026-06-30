package product

import (
	"context"
	"database/sql"
)

type Repository interface {
	Create(ctx context.Context, req CreateProductRequest) (Product, error)
	GetByID(ctx context.Context, id int) (Product, error)
	GetAll(ctx context.Context) ([]Product, error)
	Update(ctx context.Context, id int, req UpdateProductRequest) (Product, error)
	Delete(ctx context.Context, id int) error
}

type postgresRepo struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) Create(ctx context.Context, req CreateProductRequest) (Product, error) {
	var p Product
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO products (name, price, stock)
		 VALUES ($1, $2, $3)
		 RETURNING id, name, price, stock, created_at`,
		req.Name, req.Price, req.Stock,
	).Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt)
	return p, err
}

func (r *postgresRepo) GetByID(ctx context.Context, id int) (Product, error) {
	var p Product
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, price, stock, created_at FROM products WHERE id = $1`, id,
	).Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return Product{}, sql.ErrNoRows
	}
	return p, err
}

func (r *postgresRepo) GetAll(ctx context.Context) ([]Product, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, price, stock, created_at FROM products ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *postgresRepo) Update(ctx context.Context, id int, req UpdateProductRequest) (Product, error) {
	var p Product
	err := r.db.QueryRowContext(ctx,
		`UPDATE products
		 SET name = COALESCE($1, name), price = COALESCE($2, price), stock = COALESCE($3, stock)
		 WHERE id = $4
		 RETURNING id, name, price, stock, created_at`,
		req.Name, req.Price, req.Stock, id,
	).Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return Product{}, sql.ErrNoRows
	}
	return p, err
}

func (r *postgresRepo) Delete(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
