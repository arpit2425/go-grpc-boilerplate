package mapper

import (
	"url/internal/models"
	userpb "url/internal/proto/user/v1"
)

func UserToProto(u *models.User) *userpb.User {
	if u == nil {
		return nil
	}
	return &userpb.User{
		Id:   u.ID.Hex(),
		Name: u.Name,
	}
}

func UsersToProto(users []*models.User) []*userpb.User {
	pb := make([]*userpb.User, 0, len(users))
	for _, u := range users {
		pb = append(pb, UserToProto(u))
	}
	return pb
}
