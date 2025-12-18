package delete_agent

// Allowed returns whether the caller is permitted to invoke this method.
func (r *Request) Allowed() bool {
	// Authentication is checked in the handler itself using httpmw.UserCredentialsFromContext
	return true
}

