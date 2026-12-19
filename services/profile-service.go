package services

/// THIS WAS PUT HERE TO DESCRIBE HOW TO USE THE CURRENT USER MIDDLEWARE

// func GetProfile(w http.ResponseWriter, r *http.Request, repo *stores.ProfileRepository) {
// 	claims, ok := middleware.CurrentUser(r.Context())
// 	if !ok {
// 		http.Error(w, "Invalid auth token", http.StatusUnauthorized)
// 		return
// 	}

// 	user, err := repo.GetUserById(claims.Id)
// 	// ...
// }