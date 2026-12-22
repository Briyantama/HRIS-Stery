-- +goose Up
ALTER TABLE employee.employees ALTER COLUMN birth_date TYPE TEXT USING to_char(birth_date, 'YYYY-MM-DD');

-- +goose Down
ALTER TABLE employee.employees ALTER COLUMN birth_date TYPE DATE USING CASE WHEN birth_date ~ '^\d{4}-\d{2}-\d{2}$' THEN birth_date::date ELSE NULL END;
