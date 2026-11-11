package models

import (
	"time"
)

type AuditLogEntry struct {
	AdminUserID    string    `bson:"admin_user_id" json:"admin_user_id"`
	Action         string    `bson:"action" json:"action"`
	TargetResource string    `bson:"target_resource" json:"target_resource"`
	Details        string    `bson:"details" json:"details"`
	Timestamp      time.Time `bson:"timestamp" json:"timestamp"`
}
