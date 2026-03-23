package service

import "log"

type MockNotificationService struct{}

func (MockNotificationService) SendInvitationEmail(email string, vendorName string, invitationToken string) error {
	log.Printf("[MOCK EMAIL] Sending invitation to %s for vendor %s. Link: http://localhost:3000/invite?token=%s",
		email, vendorName, invitationToken)
	return nil
}
