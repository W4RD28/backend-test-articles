package service

import "context"

func (s *ArticleService) DeleteArticle(ctx context.Context, id int64) error {
	err := s.repo.DeleteArticle(ctx, id)

	return err
}
