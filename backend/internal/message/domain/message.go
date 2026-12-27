package domain

import (
	chatDomain "thothix-backend/internal/chat/domain"
	commonModels "thothix-backend/internal/common/models"
	projectDomain "thothix-backend/internal/project/domain"
	userDomain "thothix-backend/internal/users/domain"
)

// Message represents a chat or direct message in the message domain
type Message struct {
	commonModels.BaseModel
	SenderID   string              `json:"sender_id" gorm:"type:uuid;not null"`
	ChannelID  *string             `json:"channel_id,omitempty" gorm:"type:uuid"`
	ReceiverID *string             `json:"receiver_id,omitempty" gorm:"type:uuid"`
	Content    string              `json:"content"`
	Sender     *userDomain.User    `gorm:"constraint:OnDelete:RESTRICT" json:"-"`
	Channel    *chatDomain.Channel `gorm:"constraint:OnDelete:RESTRICT" json:"-"`
	Receiver   *userDomain.User    `gorm:"constraint:OnDelete:RESTRICT" json:"-"`
}

// File represents a file uploaded in a message or project
type File struct {
	commonModels.BaseModel
	MessageID *string                `json:"message_id,omitempty" gorm:"type:uuid"`
	ProjectID *string                `json:"project_id,omitempty" gorm:"type:uuid"` // Optional, can be null for files in direct messages
	URL       string                 `json:"url"`
	Message   *Message               `gorm:"constraint:OnDelete:RESTRICT" json:"-"`
	Project   *projectDomain.Project `gorm:"constraint:OnDelete:RESTRICT" json:"-"`
}
