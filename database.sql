-- Table
DROP TABLE IF EXISTS "product";
CREATE TABLE IF NOT EXISTS "product" (
	"id" SERIAL PRIMARY KEY,
	"name" VARCHAR(50) NOT NULL,
	"price" NUMERIC(10,2) NOT NULL
);

-- Values
INSERT INTO "product" ("name", "price")
VALUES ("Apple", 5.00),
("Banana", 2.00);
