package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/media"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/payout"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/service"
	stripe "github.com/stripe/stripe-go/v81"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/pkg/jwt"
)

type VendorHandler struct {
	svc        *service.VendorService
	teamSvc    *service.TeamService
	supportSvc *service.VendorSupportService
	jwtSecret  []byte
}

func NewVendorHandler(svc *service.VendorService, teamSvc *service.TeamService, supportSvc *service.VendorSupportService, jwtSecret string) *VendorHandler {
	return &VendorHandler{svc: svc, teamSvc: teamSvc, supportSvc: supportSvc, jwtSecret: []byte(jwtSecret)}
}

func (h *VendorHandler) optionalViewerID(c *gin.Context) uuid.UUID {
	auth := c.GetHeader("Authorization")
	if auth == "" {
		return uuid.Nil
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return uuid.Nil
	}
	claims, err := jwt.ValidateAccessToken(parts[1], h.jwtSecret)
	if err != nil {
		return uuid.Nil
	}
	id, err := jwt.SubjectUUID(claims)
	if err != nil {
		return uuid.Nil
	}
	return id
}

func (h *VendorHandler) bearerClaims(c *gin.Context) (*jwt.AccessClaims, bool) {
	auth := c.GetHeader("Authorization")
	if auth == "" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return nil, false
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid authorization header")
		return nil, false
	}
	claims, err := jwt.ValidateAccessToken(parts[1], h.jwtSecret)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "TOKEN_EXPIRED", "Invalid or expired token")
		return nil, false
	}
	return claims, true
}

func (h *VendorHandler) requirePlatformAdmin(c *gin.Context) (*jwt.AccessClaims, bool) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return nil, false
	}
	if claims.Role != "admin" {
		ErrorResponse(c, http.StatusForbidden, "FORBIDDEN", "Admin role required")
		return nil, false
	}
	return claims, true
}

func (h *VendorHandler) requireVendor(c *gin.Context) (uuid.UUID, bool) {
	auth := c.GetHeader("Authorization")
	if auth == "" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return uuid.Nil, false
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid authorization header")
		return uuid.Nil, false
	}
	claims, err := jwt.ValidateAccessToken(parts[1], h.jwtSecret)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "TOKEN_EXPIRED", "Invalid or expired token")
		return uuid.Nil, false
	}
	if claims.Role != "vendor" {
		ErrorResponse(c, http.StatusForbidden, "FORBIDDEN", "Vendor role required")
		return uuid.Nil, false
	}
	id, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return uuid.Nil, false
	}
	return id, true
}

// ListVendors godoc
// @Summary      Daftar toko vendor (publik)
// @Description  Pagination, filter status, pencarian nama/slug, sorting. Tanpa Bearer tetap bisa akses.
// @Tags         Vendor
// @Produce      json
// @Param        page     query     int     false  "Halaman" default(1)
// @Param        limit    query     int     false  "Ukuran halaman" default(20)
// @Param        search   query     string  false  "Cari nama/slug"
// @Param        status   query     string  false  "Filter status toko"
// @Param        sort     query     string  false  "Kolom sort"
// @Param        order    query     string  false  "asc|desc" default(desc)
// @Success      200      {object}  dto.ListVendorsSuccessResponse
// @Failure      500      {object}  dto.SwaggerErrorResponse
// @Router       /vendors [get]
func (h *VendorHandler) ListVendors(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := strings.TrimSpace(c.Query("search"))
	status := strings.TrimSpace(c.Query("status"))
	sort := strings.TrimSpace(c.Query("sort"))
	order := strings.TrimSpace(c.DefaultQuery("order", "desc"))

	data, err := h.svc.List(c.Request.Context(), page, limit, search, status, sort, order)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Vendors retrieved successfully", data)
}

// GetVendorBySlug godoc
// @Summary      Detail vendor by slug (publik)
// @Description  Jika Bearer disertakan, field sensitif dapat ditampilkan untuk pemilik/tim.
// @Tags         Vendor
// @Produce      json
// @Param        slug   path      string  true  "Slug toko"
// @Success      200    {object}  dto.VendorDetailSuccessResponse
// @Failure      400    {object}  dto.SwaggerErrorResponse
// @Failure      404    {object}  dto.SwaggerErrorResponse
// @Failure      500    {object}  dto.SwaggerErrorResponse
// @Router       /vendors/slug/{slug} [get]
func (h *VendorHandler) GetVendorBySlug(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	if slug == "" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Slug is required")
		return
	}
	viewer := h.optionalViewerID(c)
	detail, err := h.svc.GetBySlug(c.Request.Context(), slug, viewer)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			ErrorResponse(c, http.StatusNotFound, "VENDOR_NOT_FOUND", "Vendor not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Vendor retrieved successfully", detail)
}

// GetVendorByID godoc
// @Summary      Detail vendor by ID (publik)
// @Tags         Vendor
// @Produce      json
// @Param        id   path      string  true  "Vendor UUID"
// @Success      200  {object}  dto.VendorDetailSuccessResponse
// @Failure      400  {object}  dto.SwaggerErrorResponse
// @Failure      404  {object}  dto.SwaggerErrorResponse
// @Failure      500  {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id} [get]
func (h *VendorHandler) GetVendorByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	viewer := h.optionalViewerID(c)
	detail, err := h.svc.GetByID(c.Request.Context(), id, viewer)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			ErrorResponse(c, http.StatusNotFound, "VENDOR_NOT_FOUND", "Vendor not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Vendor retrieved successfully", detail)
}

// CreateVendor godoc
// @Summary      Buat toko vendor
// @Description  Membutuhkan JWT dengan role vendor. Satu user satu toko.
// @Tags         Vendor
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      dto.CreateVendorRequest  true  "Data toko"
// @Success      201      {object}  dto.CreateVendorSuccessResponse
// @Failure      400      {object}  dto.SwaggerErrorResponse
// @Failure      401      {object}  dto.SwaggerErrorResponse
// @Failure      403      {object}  dto.SwaggerErrorResponse
// @Failure      409      {object}  dto.SwaggerErrorResponse
// @Failure      500      {object}  dto.SwaggerErrorResponse
// @Router       /vendors [post]
func (h *VendorHandler) CreateVendor(c *gin.Context) {
	ownerID, ok := h.requireVendor(c)
	if !ok {
		return
	}
	var req dto.CreateVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	data, err := h.svc.Create(c.Request.Context(), ownerID, &req)
	if err != nil {
		if errors.Is(err, service.ErrAlreadyVendor) {
			ErrorResponse(c, http.StatusConflict, "ALREADY_VENDOR", "User already has a store")
			return
		}
		if errors.Is(err, service.ErrSlugTaken) {
			ErrorResponse(c, http.StatusConflict, "STORE_NAME_EXISTS", "Store name or slug already taken")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusCreated, "Vendor store created successfully. Awaiting approval.", data)
}

// PutVendor godoc
// @Summary      Update profil toko
// @Description  Pemilik toko atau admin tim (owner/admin di vendor_users).
// @Tags         Vendor
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                 true  "Vendor UUID"
// @Param        request  body      dto.UpdateVendorRequest  true  "Field opsional; hanya yang dikirim yang diubah"
// @Success      200      {object}  dto.UpdateVendorSuccessResponse
// @Failure      400      {object}  dto.SwaggerErrorResponse
// @Failure      401      {object}  dto.SwaggerErrorResponse
// @Failure      403      {object}  dto.SwaggerErrorResponse
// @Failure      404      {object}  dto.SwaggerErrorResponse
// @Failure      500      {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id} [put]
func (h *VendorHandler) PutVendor(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	var req dto.UpdateVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	data, err := h.svc.Update(c.Request.Context(), vendorID, actorID, &req)
	if err != nil {
		h.mapVendorMutationError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Vendor updated successfully", data)
}

// PutVendorStatus godoc
// @Summary      Update status toko (admin platform)
// @Description  Hanya JWT dengan role admin. Alur persetujuan pending → active/suspended.
// @Tags         Vendor
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                        true  "Vendor UUID"
// @Param        request  body      dto.UpdateVendorStatusRequest  true  "status, reason opsional"
// @Success      200      {object}  dto.UpdateVendorStatusSuccessResponse
// @Failure      400      {object}  dto.SwaggerErrorResponse
// @Failure      401      {object}  dto.SwaggerErrorResponse
// @Failure      403      {object}  dto.SwaggerErrorResponse
// @Failure      404      {object}  dto.SwaggerErrorResponse
// @Failure      500      {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/status [put]
func (h *VendorHandler) PutVendorStatus(c *gin.Context) {
	claims, ok := h.requirePlatformAdmin(c)
	if !ok {
		return
	}
	adminID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	var req dto.UpdateVendorStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	data, err := h.svc.UpdateStatus(c.Request.Context(), vendorID, adminID, &req)
	if err != nil {
		h.mapVendorMutationError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Vendor status updated successfully", data)
}

func (h *VendorHandler) mapVendorMutationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		ErrorResponse(c, http.StatusNotFound, "VENDOR_NOT_FOUND", "Vendor not found")
	case errors.Is(err, service.ErrForbiddenTeamAdmin):
		ErrorResponse(c, http.StatusForbidden, "FORBIDDEN", err.Error())
	case errors.Is(err, service.ErrNoUpdateFields):
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "At least one field must be provided")
	default:
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}

// PostLogo godoc
// @Summary      Upload logo vendor
// @Description  multipart/form-data, field `file`. Pemilik atau admin tim.
// @Tags         Vendor
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        id     path      string  true  "Vendor UUID"
// @Param        file   formData  file    true  "Gambar (jpg/png/webp)"
// @Success      200    {object}  dto.VendorLogoUploadSuccessResponse
// @Failure      400    {object}  dto.SwaggerErrorResponse
// @Failure      401    {object}  dto.SwaggerErrorResponse
// @Failure      403    {object}  dto.SwaggerErrorResponse
// @Failure      404    {object}  dto.SwaggerErrorResponse
// @Failure      503    {object}  dto.SwaggerErrorResponse
// @Failure      500    {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/logo [post]
func (h *VendorHandler) PostLogo(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	userID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "file field is required")
		return
	}
	f, err := fh.Open()
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Cannot read uploaded file")
		return
	}
	defer func() { _ = f.Close() }()

	url, err := h.svc.UploadLogo(c.Request.Context(), vendorID, userID, f)
	if err != nil {
		h.mapUploadError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Logo uploaded successfully", dto.VendorLogoUploadData{LogoURL: url})
}

// PostBanner godoc
// @Summary      Upload banner vendor
// @Description  multipart/form-data, field `file`.
// @Tags         Vendor
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        id     path      string  true  "Vendor UUID"
// @Param        file   formData  file    true  "Gambar banner"
// @Success      200    {object}  dto.VendorBannerUploadSuccessResponse
// @Failure      400    {object}  dto.SwaggerErrorResponse
// @Failure      401    {object}  dto.SwaggerErrorResponse
// @Failure      403    {object}  dto.SwaggerErrorResponse
// @Failure      404    {object}  dto.SwaggerErrorResponse
// @Failure      503    {object}  dto.SwaggerErrorResponse
// @Failure      500    {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/banner [post]
func (h *VendorHandler) PostBanner(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	userID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "file field is required")
		return
	}
	f, err := fh.Open()
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Cannot read uploaded file")
		return
	}
	defer func() { _ = f.Close() }()

	url, err := h.svc.UploadBanner(c.Request.Context(), vendorID, userID, f)
	if err != nil {
		h.mapUploadError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Banner uploaded successfully", dto.VendorBannerUploadData{BannerURL: url})
}

func (h *VendorHandler) mapUploadError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		ErrorResponse(c, http.StatusNotFound, "VENDOR_NOT_FOUND", "Vendor not found")
	case errors.Is(err, service.ErrForbiddenUpload):
		ErrorResponse(c, http.StatusForbidden, "NOT_VENDOR_OWNER", "Not the vendor owner or admin")
	case errors.Is(err, media.ErrInvalidImageType):
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid image type (allowed: jpg, png, webp)")
	case errors.Is(err, media.ErrFileTooLarge):
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "File exceeds maximum allowed size")
	case errors.Is(err, service.ErrMediaNotConfigured):
		ErrorResponse(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Media upload is not configured")
	default:
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}

// GetTeamMembers godoc
// @Summary      Daftar anggota tim
// @Tags         Team
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Vendor UUID"
// @Success      200  {object}  dto.ListTeamMembersSuccessResponse
// @Failure      401  {object}  dto.SwaggerErrorResponse
// @Failure      403  {object}  dto.SwaggerErrorResponse
// @Failure      404  {object}  dto.SwaggerErrorResponse
// @Failure      500  {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/users [get]
func (h *VendorHandler) GetTeamMembers(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	data, err := h.teamSvc.ListMembers(c.Request.Context(), vendorID, actorID)
	if err != nil {
		h.mapTeamError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Team members retrieved successfully", data)
}

// PostTeamInvitation godoc
// @Summary      Undang anggota tim
// @Description  Hanya owner/admin. Email harus sudah terdaftar di user-service.
// @Tags         Team
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                      true  "Vendor UUID"
// @Param        request  body      dto.InviteTeamMemberRequest true  "Email, role, permissions"
// @Success      201      {object}  dto.InviteCreatedSuccessResponse
// @Failure      400      {object}  dto.SwaggerErrorResponse
// @Failure      401      {object}  dto.SwaggerErrorResponse
// @Failure      403      {object}  dto.SwaggerErrorResponse
// @Failure      404      {object}  dto.SwaggerErrorResponse
// @Failure      409      {object}  dto.SwaggerErrorResponse
// @Failure      503      {object}  dto.SwaggerErrorResponse
// @Failure      500      {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/invitations [post]
func (h *VendorHandler) PostTeamInvitation(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	var req dto.InviteTeamMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	data, err := h.teamSvc.InviteMember(c.Request.Context(), vendorID, actorID, &req)
	if err != nil {
		h.mapTeamError(c, err)
		return
	}
	SuccessResponse(c, http.StatusCreated, "Invitation sent successfully", data)
}

// PostAcceptInvitation godoc
// @Summary      Terima undangan tim
// @Description  Bearer JWT: `sub` = user penerima, klaim `email` harus sama dengan undangan.
// @Tags         Team
// @Produce      json
// @Security     BearerAuth
// @Param        token  path      string  true  "Token undangan"
// @Success      200    {object}  dto.AcceptInvitationSuccessResponse
// @Failure      400    {object}  dto.SwaggerErrorResponse
// @Failure      401    {object}  dto.SwaggerErrorResponse
// @Failure      403    {object}  dto.SwaggerErrorResponse
// @Failure      404    {object}  dto.SwaggerErrorResponse
// @Failure      500    {object}  dto.SwaggerErrorResponse
// @Router       /invitations/{token}/accept [post]
func (h *VendorHandler) PostAcceptInvitation(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	userID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	token := strings.TrimSpace(c.Param("token"))
	data, err := h.teamSvc.AcceptInvitation(c.Request.Context(), token, claims.Email, userID)
	if err != nil {
		h.mapTeamError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Invitation accepted successfully", data)
}

// PutTeamMember godoc
// @Summary      Update anggota tim
// @Tags         Team
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id        path      string                       true  "Vendor UUID"
// @Param        userId    path      string                       true  "User UUID anggota"
// @Param        request   body      dto.UpdateTeamMemberRequest  true  "Role, permissions, is_active"
// @Success      200       {object}  dto.UpdateTeamMemberSuccessResponse
// @Failure      400       {object}  dto.SwaggerErrorResponse
// @Failure      401      {object}  dto.SwaggerErrorResponse
// @Failure      403      {object}  dto.SwaggerErrorResponse
// @Failure      404      {object}  dto.SwaggerErrorResponse
// @Failure      500      {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/users/{userId} [put]
func (h *VendorHandler) PutTeamMember(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	targetUserID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid user ID")
		return
	}
	var req dto.UpdateTeamMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	data, err := h.teamSvc.UpdateMember(c.Request.Context(), vendorID, actorID, targetUserID, &req)
	if err != nil {
		h.mapTeamError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Team member updated successfully", data)
}

// DeleteTeamMember godoc
// @Summary      Hapus anggota tim
// @Tags         Team
// @Produce      json
// @Security     BearerAuth
// @Param        id      path      string  true  "Vendor UUID"
// @Param        userId  path      string  true  "User UUID anggota"
// @Success      200     {object}  dto.OperationSuccessNilDataResponse
// @Failure      400      {object}  dto.SwaggerErrorResponse
// @Failure      401      {object}  dto.SwaggerErrorResponse
// @Failure      403      {object}  dto.SwaggerErrorResponse
// @Failure      404      {object}  dto.SwaggerErrorResponse
// @Failure      500      {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/users/{userId} [delete]
func (h *VendorHandler) DeleteTeamMember(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	targetUserID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid user ID")
		return
	}
	if err := h.teamSvc.RemoveMember(c.Request.Context(), vendorID, actorID, targetUserID); err != nil {
		h.mapTeamError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Team member removed successfully", nil)
}

func (h *VendorHandler) mapTeamError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		ErrorResponse(c, http.StatusNotFound, "VENDOR_NOT_FOUND", "Vendor not found")
	case errors.Is(err, service.ErrForbiddenTeam), errors.Is(err, service.ErrForbiddenTeamAdmin):
		ErrorResponse(c, http.StatusForbidden, "FORBIDDEN", err.Error())
	case errors.Is(err, service.ErrInvitationExpired):
		ErrorResponse(c, http.StatusBadRequest, "INVITATION_EXPIRED", "Invitation has expired")
	case errors.Is(err, service.ErrInvitationAlreadyHandled):
		ErrorResponse(c, http.StatusBadRequest, "INVITATION_ALREADY_ACCEPTED", "Invitation already accepted or invalid")
	case errors.Is(err, service.ErrInvitationNotFound):
		ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Invitation not found")
	case errors.Is(err, service.ErrTeamMemberNotFound):
		ErrorResponse(c, http.StatusNotFound, "TEAM_MEMBER_NOT_FOUND", "Team member not found")
	case errors.Is(err, service.ErrCannotRemoveOwner), errors.Is(err, service.ErrCannotDemoteOwner):
		ErrorResponse(c, http.StatusBadRequest, "CANNOT_REMOVE_OWNER", err.Error())
	case errors.Is(err, service.ErrCannotAssignOwner):
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, service.ErrDuplicateInvitation):
		ErrorResponse(c, http.StatusConflict, "DUPLICATE_INVITATION", "Pending invitation already exists for this email")
	case errors.Is(err, service.ErrInvalidInviteRole):
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Cannot invite with owner role")
	case errors.Is(err, service.ErrEmailMismatch):
		ErrorResponse(c, http.StatusForbidden, "FORBIDDEN", "Email does not match invitation")
	case errors.Is(err, service.ErrMissingEmailClaim):
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Access token must include email to accept invitation")
	case errors.Is(err, service.ErrInviteeNotRegistered):
		ErrorResponse(c, http.StatusBadRequest, "INVITEE_NOT_REGISTERED", "User must be registered before receiving a team invitation")
	case errors.Is(err, service.ErrUserServiceUnavailable):
		ErrorResponse(c, http.StatusServiceUnavailable, "USER_SERVICE_UNAVAILABLE", "User directory is temporarily unavailable; try again later")
	default:
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}

// GetBankAccounts godoc
// @Summary      Daftar rekening payout (token)
// @Tags         Bank
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Vendor UUID"
// @Success      200  {object}  dto.ListBankAccountsSuccessResponse
// @Failure      401  {object}  dto.SwaggerErrorResponse
// @Failure      403  {object}  dto.SwaggerErrorResponse
// @Failure      404  {object}  dto.SwaggerErrorResponse
// @Failure      500  {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/bank-accounts [get]
func (h *VendorHandler) GetBankAccounts(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	data, err := h.supportSvc.ListBankAccounts(c.Request.Context(), vendorID, actorID)
	if err != nil {
		h.mapSupportError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Bank accounts retrieved successfully", data)
}

// PostBankAccount godoc
// @Summary      Tambah rekening payout
// @Description  Body berisi `payout_token` dari payment gateway, bukan nomor rekening mentah.
// @Tags         Bank
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                     true  "Vendor UUID"
// @Param        request  body      dto.CreateBankAccountRequest true  "Token & metadata"
// @Success      201      {object}  dto.BankAccountCreatedSuccessResponse
// @Failure      400      {object}  dto.SwaggerErrorResponse
// @Failure      401      {object}  dto.SwaggerErrorResponse
// @Failure      403      {object}  dto.SwaggerErrorResponse
// @Failure      404      {object}  dto.SwaggerErrorResponse
// @Failure      409      {object}  dto.SwaggerErrorResponse
// @Failure      502      {object}  dto.SwaggerErrorResponse
// @Failure      500      {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/bank-accounts [post]
func (h *VendorHandler) PostBankAccount(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	var req dto.CreateBankAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	data, err := h.supportSvc.AddBankAccount(c.Request.Context(), vendorID, actorID, &req)
	if err != nil {
		h.mapSupportError(c, err)
		return
	}
	SuccessResponse(c, http.StatusCreated, "Bank account added successfully", data)
}

// PutBankAccount godoc
// @Summary      Update nama pemilik rekening (metadata)
// @Tags         Bank
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id          path      string                       true  "Vendor UUID"
// @Param        accountId   path      string                       true  "Bank account UUID"
// @Param        request     body      dto.UpdateBankAccountRequest true  "account_holder_name"
// @Success      200         {object}  dto.OperationSuccessNilDataResponse
// @Failure      400         {object}  dto.SwaggerErrorResponse
// @Failure      401         {object}  dto.SwaggerErrorResponse
// @Failure      403         {object}  dto.SwaggerErrorResponse
// @Failure      404         {object}  dto.SwaggerErrorResponse
// @Failure      500         {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/bank-accounts/{accountId} [put]
func (h *VendorHandler) PutBankAccount(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	accountID, err := uuid.Parse(c.Param("accountId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid account ID")
		return
	}
	var req dto.UpdateBankAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	if err := h.supportSvc.UpdateBankAccount(c.Request.Context(), vendorID, actorID, accountID, &req); err != nil {
		h.mapSupportError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Bank account updated successfully", nil)
}

// DeleteBankAccount godoc
// @Summary      Hapus rekening payout (soft delete)
// @Tags         Bank
// @Produce      json
// @Security     BearerAuth
// @Param        id         path      string  true  "Vendor UUID"
// @Param        accountId  path      string  true  "Bank account UUID"
// @Success      200        {object}  dto.OperationSuccessNilDataResponse
// @Failure      400        {object}  dto.SwaggerErrorResponse
// @Failure      401        {object}  dto.SwaggerErrorResponse
// @Failure      403        {object}  dto.SwaggerErrorResponse
// @Failure      404        {object}  dto.SwaggerErrorResponse
// @Failure      500        {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/bank-accounts/{accountId} [delete]
func (h *VendorHandler) DeleteBankAccount(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	accountID, err := uuid.Parse(c.Param("accountId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid account ID")
		return
	}
	if err := h.supportSvc.DeleteBankAccount(c.Request.Context(), vendorID, actorID, accountID); err != nil {
		h.mapSupportError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Bank account deleted successfully", nil)
}

// PutBankAccountPrimary godoc
// @Summary      Set rekening utama
// @Tags         Bank
// @Produce      json
// @Security     BearerAuth
// @Param        id         path      string  true  "Vendor UUID"
// @Param        accountId  path      string  true  "Bank account UUID"
// @Success      200        {object}  dto.OperationSuccessNilDataResponse
// @Failure      400        {object}  dto.SwaggerErrorResponse
// @Failure      401        {object}  dto.SwaggerErrorResponse
// @Failure      403        {object}  dto.SwaggerErrorResponse
// @Failure      404        {object}  dto.SwaggerErrorResponse
// @Failure      500        {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/bank-accounts/{accountId}/primary [put]
func (h *VendorHandler) PutBankAccountPrimary(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	accountID, err := uuid.Parse(c.Param("accountId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid account ID")
		return
	}
	if err := h.supportSvc.SetPrimaryBankAccount(c.Request.Context(), vendorID, actorID, accountID); err != nil {
		h.mapSupportError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Primary bank account updated successfully", nil)
}

// GetVendorSettings godoc
// @Summary      Daftar pengaturan vendor (JSONB)
// @Tags         Settings
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Vendor UUID"
// @Success      200  {object}  dto.ListVendorSettingsSuccessResponse
// @Failure      401  {object}  dto.SwaggerErrorResponse
// @Failure      403  {object}  dto.SwaggerErrorResponse
// @Failure      404  {object}  dto.SwaggerErrorResponse
// @Failure      500  {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/settings [get]
func (h *VendorHandler) GetVendorSettings(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	data, err := h.supportSvc.ListSettings(c.Request.Context(), vendorID, actorID)
	if err != nil {
		h.mapSupportError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Settings retrieved successfully", data)
}

// PutVendorSetting godoc
// @Summary      Upsert satu pengaturan by key
// @Tags         Settings
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                         true  "Vendor UUID"
// @Param        key      path      string                         true  "Setting key"
// @Param        request  body      dto.UpdateVendorSettingRequest true  "setting_value (JSON)"
// @Success      200      {object}  dto.VendorSettingUpdatedSuccessResponse
// @Failure      400      {object}  dto.SwaggerErrorResponse
// @Failure      401      {object}  dto.SwaggerErrorResponse
// @Failure      403      {object}  dto.SwaggerErrorResponse
// @Failure      404      {object}  dto.SwaggerErrorResponse
// @Failure      500      {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/settings/{key} [put]
func (h *VendorHandler) PutVendorSetting(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	key := strings.TrimSpace(c.Param("key"))
	var req dto.UpdateVendorSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	data, err := h.supportSvc.UpdateSetting(c.Request.Context(), vendorID, actorID, key, &req)
	if err != nil {
		h.mapSupportError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Setting updated successfully", data)
}

// GetVendorDashboard godoc
// @Summary      Statistik dashboard vendor
// @Description  Agregat placeholder + data toko; query opsional start_date & end_date (YYYY-MM-DD).
// @Tags         Dashboard
// @Produce      json
// @Security     BearerAuth
// @Param        id          path      string  true  "Vendor UUID"
// @Param        start_date  query     string  false  "Mulai periode"
// @Param        end_date    query     string  false  "Akhir periode"
// @Success      200         {object}  dto.VendorDashboardSuccessResponse
// @Failure      400         {object}  dto.SwaggerErrorResponse
// @Failure      401         {object}  dto.SwaggerErrorResponse
// @Failure      403         {object}  dto.SwaggerErrorResponse
// @Failure      404         {object}  dto.SwaggerErrorResponse
// @Failure      500         {object}  dto.SwaggerErrorResponse
// @Router       /vendors/{id}/dashboard [get]
func (h *VendorHandler) GetVendorDashboard(c *gin.Context) {
	claims, ok := h.bearerClaims(c)
	if !ok {
		return
	}
	actorID, err := jwt.SubjectUUID(claims)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return
	}
	vendorID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid vendor ID")
		return
	}
	start := c.Query("start_date")
	end := c.Query("end_date")
	data, err := h.supportSvc.GetDashboard(c.Request.Context(), vendorID, actorID, start, end)
	if err != nil {
		h.mapSupportError(c, err)
		return
	}
	SuccessResponse(c, http.StatusOK, "Dashboard stats retrieved successfully", data)
}

func (h *VendorHandler) mapSupportError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		ErrorResponse(c, http.StatusNotFound, "VENDOR_NOT_FOUND", "Vendor not found")
	case errors.Is(err, service.ErrForbiddenTeam), errors.Is(err, service.ErrForbiddenTeamAdmin):
		ErrorResponse(c, http.StatusForbidden, "FORBIDDEN", err.Error())
	case errors.Is(err, service.ErrBankAccountNotFound):
		ErrorResponse(c, http.StatusNotFound, "BANK_ACCOUNT_NOT_FOUND", "Bank account not found")
	case errors.Is(err, service.ErrInvalidSettingKey):
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid setting key")
	case errors.Is(err, service.ErrValidationPayoutToken), errors.Is(err, service.ErrValidationLast4Digits), errors.Is(err, service.ErrValidationSettingValue):
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, payout.ErrConnectedAccountRequired), errors.Is(err, payout.ErrUnsupportedStripeToken),
		errors.Is(err, payout.ErrStripeTokenNotBankAccount), errors.Is(err, payout.ErrStripeLast4Mismatch),
		errors.Is(err, payout.ErrStripeInvalidToken):
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, service.ErrDuplicatePayoutToken):
		ErrorResponse(c, http.StatusConflict, "DUPLICATE_PAYOUT_TOKEN", err.Error())
	case errors.Is(err, service.ErrDashboardDateRange):
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	default:
		var stripeErr *stripe.Error
		if errors.As(err, &stripeErr) {
			ErrorResponse(c, http.StatusBadGateway, "STRIPE_ERROR", "Validasi token gagal pada payment provider")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}
