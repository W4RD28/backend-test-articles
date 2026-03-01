-- +goose Up
SELECT 'up SQL query';
CREATE TABLE articles (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    category VARCHAR(100),
    created_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(100) NOT NULL DEFAULT 'Draft',
    CONSTRAINT articles_status_check
        CHECK (status IN ('Publish', 'Draft', 'Thrash'))
);

-- +goose Down
SELECT 'down SQL query';
DROP TABLE IF EXISTS articles;
