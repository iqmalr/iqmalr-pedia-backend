package dto

// UpdateProfileRequest for PUT /users/{id}
type UpdateProfileRequest struct {
	FullName  *string `json:"full_name"`
	AvatarURL *string `json:"avatar_url"`
	Email     *string `json:"email"`
}
