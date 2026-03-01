package repository

import (
	"context"
)

func (r *ArticleRepository) DeleteArticle(ctx context.Context, id int64) error {
	err := r.q.DeleteArticle(ctx, id)
	return err
}
