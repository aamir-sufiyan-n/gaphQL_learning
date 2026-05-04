package graph

import (
	"context"
	"fmt"
	"graphQL/database"
	"graphQL/graph/model"
	"graphQL/models"
)
func (r *mutationResolver) CreateUser(ctx context.Context, name string, email string, age int32) (*model.User, error) {
	NewUser := models.User{
		Name:  name,
		Email: email,
		Age:   age,
	}
	database.DB.Create(&NewUser)
	return &model.User{
		ID:    fmt.Sprintf("%d", NewUser.ID),
		Name:  NewUser.Name,
		Email: NewUser.Email,
		Age:   NewUser.Age,
	}, nil
}

func (r *queryResolver) Users(ctx context.Context) ([]*model.User, error) {
	var users []models.User
	database.DB.Find(&users)

	var gqlUsers []*model.User
	for _, u := range users {
		gqlUsers = append(gqlUsers, &model.User{
			ID:    fmt.Sprintf("%d", u.ID),
			Name:  u.Name,
			Age:   u.Age,
			Email: u.Email,
		})
	}
	return gqlUsers, nil
}

func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }