package auth

// private (can be used only in that package)
func extractSession() string {
	return "loggedIn"
}

// public (can be used outside the package)
func GetSession() string {
	return extractSession()
}
