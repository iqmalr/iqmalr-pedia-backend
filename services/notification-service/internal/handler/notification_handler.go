package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/service"
	"go.uber.org/zap"
)

// NotificationHandler handles user-facing notification endpoints.
type NotificationHandler struct {
	svc    service.NotificationService
	logger *zap.Logger
}

// NewNotificationHandler constructs a NotificationHandler.
func NewNotificationHandler(svc service.NotificationService, logger *zap.Logger) *NotificationHandler {
	return &NotificationHandler{svc: svc, logger: logger}
}

// ListNotifications handles GET /notifications.
func (h *NotificationHandler) ListNotifications(c *gin.Context) {
	userID, ok := mustUserID(c)
	if !ok {
		return
	}

	var q dto.ListNotificationsRequest
	if err := c.ShouldBindQuery(&q); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.GetUserNotifications(c.Request.Context(), userID, &q)
	if err != nil {
		h.logger.Error("list notifications", zap.String("user_id", userID.String()), zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch notifications")
		return
	}

	SuccessResponse(c, http.StatusOK, "notifications retrieved", resp)
}

// MarkRead handles PUT /notifications/:id/read.
func (h *NotificationHandler) MarkRead(c *gin.Context) {
	userID, ok := mustUserID(c)
	if !ok {
		return
	}

	notifID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_ID", "invalid notification id")
		return
	}

	resp, err := h.svc.MarkRead(c.Request.Context(), userID, notifID)
	if err != nil {
		h.logger.Error("mark read", zap.Error(err))
		ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "notification not found or not owned by user")
		return
	}

	SuccessResponse(c, http.StatusOK, "notification marked as read", resp)
}

// MarkAllRead handles PUT /notifications/read-all.
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	userID, ok := mustUserID(c)
	if !ok {
		return
	}

	resp, err := h.svc.MarkAllRead(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error("mark all read", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to mark all as read")
		return
	}

	SuccessResponse(c, http.StatusOK, "all notifications marked as read", resp)
}

// Delete handles DELETE /notifications/:id.
func (h *NotificationHandler) Delete(c *gin.Context) {
	userID, ok := mustUserID(c)
	if !ok {
		return
	}

	notifID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_ID", "invalid notification id")
		return
	}

	resp, err := h.svc.Delete(c.Request.Context(), userID, notifID)
	if err != nil {
		h.logger.Error("delete notification", zap.Error(err))
		ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "notification not found or not owned by user")
		return
	}

	SuccessResponse(c, http.StatusOK, "notification deleted", resp)
}

// UnreadCount handles GET /notifications/unread-count.
func (h *NotificationHandler) UnreadCount(c *gin.Context) {
	userID, ok := mustUserID(c)
	if !ok {
		return
	}

	resp, err := h.svc.GetUnreadCount(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error("get unread count", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to get unread count")
		return
	}

	SuccessResponse(c, http.StatusOK, "unread count retrieved", resp)
}

// mustUserID extracts the user_id UUID set by RequireAuth middleware.
// If absent it writes a 401 and returns false.
func mustUserID(c *gin.Context) (uuid.UUID, bool) {
	raw, exists := c.Get("user_id")
	if !exists {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "user not authenticated")
		return uuid.Nil, false
	}
	id, ok := raw.(uuid.UUID)
	if !ok {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user identity")
		return uuid.Nil, false
	}
	return id, true
}
