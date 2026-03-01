-- name: CreateArticle :one
INSERT INTO public.articles (
    title,
    content,
    category,
    status
) VALUES (
    $1, $2, $3, $4
)
RETURNING id, title, content, category, created_date, updated_date, status;


-- name: ListArticles :many
SELECT
    id,
    title,
    content,
    category,
    created_date,
    updated_date,
    status
FROM public.articles
ORDER BY created_date DESC
LIMIT $1 OFFSET $2;

-- name: CountArticles :one
SELECT COUNT(*) 
FROM public.articles;

-- name: GetArticleByID :one
SELECT
    id,
    title,
    content,
    category,
    created_date,
    updated_date,
    status
FROM public.articles
WHERE id = $1;


-- name: UpdateArticle :one
UPDATE public.articles
SET
    title = $2,
    content = $3,
    category = $4,
    status = $5,
    updated_date = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING id, title, content, category, created_date, updated_date, status;


-- name: DeleteArticle :exec
DELETE FROM public.articles
WHERE id = $1;
