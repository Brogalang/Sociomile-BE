package domain

type DashboardStats struct {
	TotalConversations int64  `json:"total_conversations"`
	OpenTickets        int64  `json:"open_tickets"`
	Resolved      int64  `json:"resolved"`
	AvgResponseTime    string `json:"avg_response_time"`
}