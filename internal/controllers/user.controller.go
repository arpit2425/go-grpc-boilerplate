package controllers

import (
	"context"

	userpb "url/internal/proto/user/v1"
	"url/internal/services"

	"connectrpc.com/connect"
)

type UserController struct {
	service services.UserService
}

func NewUserController(service services.UserService) *UserController {
	return &UserController{service: service}
}

func (c *UserController) GetUser(
	ctx context.Context,
	req *connect.Request[userpb.GetUserRequest],
) (*connect.Response[userpb.GetUserResponse], error) {

	user, err := c.service.GetUser(ctx, req.Msg.Id)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&userpb.GetUserResponse{
		Id:   user.ID.Hex(),
		Name: user.Name,
	}), nil
}
func (c UserController) CreateUser(ctx context.Context, req *connect.Request[userpb.CreateUserRequest]) (*connect.Response[userpb.CreateUserResponse], error) {
	user, err := c.service.CreateUser(ctx, req.Msg.Name)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&userpb.CreateUserResponse{
		Id: user.ID.Hex(),
	}), nil
}
