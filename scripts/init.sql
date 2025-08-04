DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'product') THEN
        CREATE TABLE "product" (
            "id" SERIAL PRIMARY KEY,
            "name" VARCHAR(50) NOT NULL,
            "price" NUMERIC(10,2) NOT NULL
        );

        INSERT INTO "product" ("name", "price")
        VALUES ('Apple', 5.00),
               ('Banana', 2.00);
    END IF;
END
$$;
