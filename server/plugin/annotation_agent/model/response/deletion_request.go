package response

import "time"

// DeletionRequestRecord is a safe review queue row.
type DeletionRequestRecord struct {
	ID            uint       `json:"ID"`
	CreatedAt     time.Time  `json:"createdAt"`
	ProfileID     uint       `json:"profileID"`
	ProfileName   string     `json:"profileName"`
	Status        string     `json:"status"`
	Reason        string     `json:"reason"`
	RequestedBy   uint       `json:"requestedBy"`
	RequesterName string     `json:"requesterName"`
	ReviewedBy    *uint      `json:"reviewedBy"`
	ReviewerName  string     `json:"reviewerName"`
	ReviewNote    string     `json:"reviewNote"`
	ReviewedAt    *time.Time `json:"reviewedAt"`
}
