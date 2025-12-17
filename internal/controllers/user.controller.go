package controllers

import (
	"context"

	"connectrpc.com/connect"
	userpb "url/internal/proto/user/v1"
	"url/internal/services"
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
		Id:   user.ID,
		Name: user.Name,
	}), nil
}
