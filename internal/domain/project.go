package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Project struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"       json:"id"`
	OwnerUID       primitive.ObjectID `bson:"owner_uid"           json:"owner_uid"`
	Title          string             `bson:"title"               json:"title"`
	Year           int                `bson:"year"                json:"year"`
	Location       string             `bson:"location"            json:"location"`
	TargetAudience string             `bson:"target_audience"     json:"target_audience"`
	Details        string             `bson:"details"             json:"details"`
	Impact         string             `bson:"impact"              json:"impact"`
	Methodology    string             `bson:"methodology"         json:"methodology"`
	Icon           string             `bson:"icon,omitempty"      json:"icon,omitempty"`
	Status         string             `bson:"status"              json:"status"`
	Course         string             `bson:"course"              json:"course"`
	Area           string             `bson:"area"                json:"area"`
	Complexity     string             `bson:"complexity"          json:"complexity"`
	ODS            []string           `bson:"ods"                 json:"ods"`
	Budget         float64            `bson:"budget"              json:"budget"`
	Materials      string             `bson:"materials,omitempty" json:"materials,omitempty"`
	Partnerships   string             `bson:"partnerships,omitempty" json:"partnerships,omitempty"`
	TermsAccepted  bool               `bson:"terms"               json:"terms"`
	PublicData     bool               `bson:"public_data"         json:"public_data"`
	CreatedAt      time.Time          `bson:"created_at"          json:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at"          json:"updated_at"`
}

type Member struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ProjectID primitive.ObjectID `bson:"project_id"    json:"project_id"`
	UserID    primitive.ObjectID `bson:"user_id"       json:"user_id"`
	Role      string             `bson:"role"          json:"role"`
	Status    string             `bson:"status"        json:"status"`
	JoinedAt  time.Time          `bson:"joined_at"     json:"joined_at"`
	CreatedAt time.Time          `bson:"created_at"    json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at"    json:"updated_at"`
}

type ODS struct {
	Number      int      `json:"number"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Emoji       string   `json:"emoji"`
	ImageURL    string   `json:"image_url"`
	Targets     []string `json:"targets"`
}

type CreateProjectRequest struct {
	Title          string   `json:"title"           binding:"required"`
	Year           int      `json:"year"            binding:"required"`
	Location       string   `json:"location"        binding:"required"`
	TargetAudience string   `json:"target_audience" binding:"required"`
	Details        string   `json:"details"         binding:"required"`
	Impact         string   `json:"impact"          binding:"required"`
	Methodology    string   `json:"methodology"     binding:"required"`
	Icon           string   `json:"icon"`
	Status         string   `json:"status"`
	Course         string   `json:"course"          binding:"required"`
	Area           string   `json:"area"            binding:"required"`
	Complexity     string   `json:"complexity"      binding:"required"`
	ODS            []string `json:"ods"`
	Budget         float64  `json:"budget"`
	Materials      string   `json:"materials"`
	Partnerships   string   `json:"partnerships"`
	TermsAccepted  bool     `json:"terms_accepted"`
	PublicData     bool     `json:"public_data"`
	MemberEmails   []string `json:"member_emails"`
}

type UpdateProjectRequest struct {
	Title          *string  `json:"title,omitempty"`
	Year           *int     `json:"year,omitempty"`
	Location       *string  `json:"location,omitempty"`
	TargetAudience *string  `json:"target_audience,omitempty"`
	Details        *string  `json:"details,omitempty"`
	Impact         *string  `json:"impact,omitempty"`
	Methodology    *string  `json:"methodology,omitempty"`
	Icon           *string  `json:"icon,omitempty"`
	Status         *string  `json:"status,omitempty"`
	Course         *string  `json:"course,omitempty"`
	Area           *string  `json:"area,omitempty"`
	Complexity     *string  `json:"complexity,omitempty"`
	ODS            []string `json:"ods,omitempty"`
	Budget         *float64 `json:"budget,omitempty"`
	Materials      *string  `json:"materials,omitempty"`
	Partnerships   *string  `json:"partnerships,omitempty"`
	UpdatedAt      time.Time
}

type AddMemberRequest struct {
	UserFirebaseUID string `json:"user_firebase_uid" binding:"required"`
	Role            string `json:"role"`
}
