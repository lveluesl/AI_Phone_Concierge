package upsert_faq

type Request struct {
	AgentID  string   `json:"agentId"`
	ID       *string  `json:"id,omitempty"`
	Question string   `json:"question"`
	Variants []string `json:"variants"`
	Answer   string   `json:"answer"`
}

type Response struct {
	FAQID     string `json:"faqId"`
	UpdatedAt string `json:"updatedAt"`
}
