package repository

import (
	"api/internal/model"
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	connection *pgxpool.Pool
}

func NewProductRepository(connection *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{
		connection: connection,
	}
}

func (pr *ProductRepository) CreateProduct(product *model.Product) error {
	const query = `INSERT INTO "product" ("name", "price")
	VALUES ($1, $2)
	RETURNING "id"`

	row := pr.connection.QueryRow(
		context.Background(),
		query,
		product.Name,
		product.Price)

	err := row.Scan(&product.Id)

	return err
}

func (pr *ProductRepository) GetProducts() ([]model.Product, error) {
	const query = `SELECT "id", "name", "price"
	FROM "product"
	ORDER BY "id"`

	rows, err := pr.connection.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var productList []model.Product
	var productObj model.Product

	for rows.Next() {
		err = rows.Scan(
			&productObj.Id,
			&productObj.Name,
			&productObj.Price)

		if err != nil {
			return []model.Product{}, err
		}

		productList = append(productList, productObj)
	}

	return productList, nil
}

func (pr *ProductRepository) GetProductById(id int) (*model.Product, error) {
	const query = `SELECT "name", "price"
	FROM "product"
	WHERE "id" = $1`

	product := model.Product{
		Id: id,
	}

	row := pr.connection.QueryRow(
		context.Background(),
		query,
		id)

	err := row.Scan(
		&product.Name,
		&product.Price)

	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (pr *ProductRepository) UpdateProduct(id int, product *model.Product) error {
	const query = `UPDATE "product"
		SET "name" = $1, "price" = $2
		WHERE "id" = $3`

	cmdTag, err := pr.connection.Exec(
		context.Background(),
		query,
		product.Name,
		product.Price,
		id,
	)

	if cmdTag.RowsAffected() == 0 {
		return sql.ErrNoRows
	}

	return err
}

func (pr *ProductRepository) DeleteProduct(id int) (*model.Product, error) {
	const query = `DELETE FROM "product"
	WHERE "id" = $1
	RETURNING "id", "name", "price"`

	var product model.Product

	row := pr.connection.QueryRow(
		context.Background(),
		query,
		id)

	err := row.Scan(
		&product.Id,
		&product.Name,
		&product.Price)

	if err != nil {
		return nil, err
	}

	return &product, nil
}
