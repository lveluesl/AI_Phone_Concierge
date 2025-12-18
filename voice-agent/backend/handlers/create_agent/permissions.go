package create_agent

// Allowed returns whether the caller is permitted to invoke this method.
// For Agent.create_agent, authentication is required.
func (r *Request) Allowed() bool {
	// Authentication is checked in the handler itself using httpmw.UserCredentialsFromContext
	// This method is kept for consistency with the handler pattern but always returns true
	// since the actual auth check happens in the handler logic
	return true
}

