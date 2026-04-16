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

// SendBulk handles POST /notifications/send-bulk.
func (h *NotificationHandler) SendBulk(c *gin.Context) {
	var req dto.SendBulkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	if len(req.UserIDs) == 0 && req.UserSegment == nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "userIds or userSegment required")
		return
	}

	resp, err := h.svc.SendBulk(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("send bulk", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to send bulk notifications")
		return
	}
	SuccessResponse(c, http.StatusCreated, "Bulk notifications sent", resp)
}

// TestNotification handles POST /notifications/test.
func (h *NotificationHandler) TestNotification(c *gin.Context) {
	var req dto.TestNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.TestNotification(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("test notification", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to send test notification")
		return
	}
	SuccessResponse(c, http.StatusOK, "Test notification sent", resp)
}

// GetStatistics handles GET /notifications/statistics.
func (h *NotificationHandler) GetStatistics(c *gin.Context) {
	raw, exists := c.Get("user_id")
	if !exists {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "user not authenticated")
		return
	}
	userID, ok := raw.(uuid.UUID)
	if !ok {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user identity")
		return
	}

	resp, err := h.svc.GetStatistics(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error("get statistics", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to get statistics")
		return
	}
	SuccessResponse(c, http.StatusOK, "Statistics retrieved", resp)
}
