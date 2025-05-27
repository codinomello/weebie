package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID       primitive.ObjectID `bson:"_id,omitempty"       json:"id"`
	UID      string             `bson:"uid"                 json:"uid"`
	Name     string             `bson:"name"                json:"name"`
	Email    string             `bson:"email"               json:"email"`
	Password string             `bson:"password,omitempty"  json:"-"`
	Phone    string             `bson:"phone,omitempty"     json:"phone,omitempty"`
	Age      int                `bson:"age,omitempty"       json:"age,omitempty"`
	CPF      string             `bson:"cpf,omitempty"       json:"cpf,omitempty"`
	RG       string             `bson:"rg,omitempty"        json:"rg,omitempty"`
	Sex      string             `bson:"sex,omitempty"       json:"sex,omitempty"`
	Provider string             `bson:"provider,omitempty"  json:"provider,omitempty"`

	CEP          string `bson:"cep,omitempty"          json:"cep,omitempty"`
	Address      string `bson:"address,omitempty"      json:"address,omitempty"`
	Number       string `bson:"number,omitempty"       json:"number,omitempty"`
	Complement   string `bson:"complement,omitempty"   json:"complement,omitempty"`
	Neighborhood string `bson:"neighborhood,omitempty" json:"neighborhood,omitempty"`
	City         string `bson:"city,omitempty"         json:"city,omitempty"`
	State        string `bson:"state,omitempty"        json:"state,omitempty"`

	Role      string     `bson:"role"                    json:"role"`
	Status    string     `bson:"status"                  json:"status"`
	Terms     bool       `bson:"terms"                   json:"terms"`
	CreatedAt time.Time  `bson:"created_at"              json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at"              json:"updated_at"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty"    json:"deleted_at,omitempty"`
}

func (u *User) SetDefaults() {
	now := time.Now()
	if u.Role == "" {
		u.Role = "user"
	}
	if u.Status == "" {
		u.Status = "active"
	}
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	u.UpdatedAt = now
}

func (u *User) Response() map[string]any {
	return map[string]any{
		"id":         u.ID,
		"uid":        u.UID,
		"name":       u.Name,
		"email":      u.Email,
		"phone":      u.Phone,
		"role":       u.Role,
		"status":     u.Status,
		"created_at": u.CreatedAt,
	}
}

type CreateUserRequest struct {
	Name         string `json:"name"     binding:"required"`
	Email        string `json:"email"    binding:"required,email"`
	Password     string `json:"password" binding:"required"`
	IDToken      string `json:"id_token" binding:"required"`
	Phone        string `json:"phone"`
	Age          int    `json:"age"`
	CPF          string `json:"cpf"`
	RG           string `json:"rg"`
	Sex          string `json:"sex"`
	CEP          string `json:"cep"`
	Address      string `json:"address"`
	Number       string `json:"number"`
	Complement   string `json:"complement"`
	Neighborhood string `json:"neighborhood"`
	City         string `json:"city"`
	State        string `json:"state"`
	Terms        bool   `json:"terms"`
}

type LoginRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

type SocialLoginRequest struct {
	IDToken  string `json:"id_token"`
	Provider string `json:"provider"`
	Email    string `json:"email"`
	Name     string `json:"name"`
}
