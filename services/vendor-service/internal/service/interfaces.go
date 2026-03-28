package service

// NotificationService sends invitation notifications (actual implementation to follow).
type NotificationService interface {
	SendInvitationEmail(email string, vendorName string, invitationToken string) error
}
