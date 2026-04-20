package dto

import "time"

// SwaggerMeta metadata pada response API.
type SwaggerMeta struct {
	RequestID string    `json:"request_id" example:"01926f5e-3a7b-7c2c-a1e2-4b8d9e1f3c2a"`
	Timestamp time.Time `json:"timestamp"`
}

// SwaggerError isi field error pada response gagal.
type SwaggerError struct {
	Code    string `json:"code" example:"VALIDATION_ERROR"`
	Message string `json:"message" example:"Validation failed"`
}

// SwaggerErrorResponse format response error standar.
type SwaggerErrorResponse struct {
	Success bool         `json:"success" example:"false"`
	Error   SwaggerError `json:"error"`
	Meta    SwaggerMeta  `json:"meta"`
}

// --- Success wrappers (untuk dokumentasi Swagger) ---

type ListVendorsSuccessResponse struct {
	Success bool            `json:"success" example:"true"`
	Message string          `json:"message" example:"Vendors retrieved successfully"`
	Data    ListVendorsData `json:"data"`
	Meta    SwaggerMeta     `json:"meta"`
}

type VendorDetailSuccessResponse struct {
	Success bool         `json:"success" example:"true"`
	Message string       `json:"message" example:"Vendor retrieved successfully"`
	Data    VendorDetail `json:"data"`
	Meta    SwaggerMeta  `json:"meta"`
}

type CreateVendorSuccessResponse struct {
	Success bool             `json:"success" example:"true"`
	Message string           `json:"message" example:"Vendor store created successfully"`
	Data    CreateVendorData `json:"data"`
	Meta    SwaggerMeta      `json:"meta"`
}

type VendorLogoUploadSuccessResponse struct {
	Success bool               `json:"success" example:"true"`
	Message string             `json:"message" example:"Logo uploaded successfully"`
	Data    VendorLogoUploadData `json:"data"`
	Meta    SwaggerMeta        `json:"meta"`
}

type VendorBannerUploadSuccessResponse struct {
	Success bool                 `json:"success" example:"true"`
	Message string               `json:"message" example:"Banner uploaded successfully"`
	Data    VendorBannerUploadData `json:"data"`
	Meta    SwaggerMeta          `json:"meta"`
}

type UpdateVendorSuccessResponse struct {
	Success bool             `json:"success" example:"true"`
	Message string           `json:"message" example:"Vendor updated successfully"`
	Data    UpdateVendorData `json:"data"`
	Meta    SwaggerMeta      `json:"meta"`
}

type UpdateVendorStatusSuccessResponse struct {
	Success bool                   `json:"success" example:"true"`
	Message string                 `json:"message" example:"Vendor status updated successfully"`
	Data    UpdateVendorStatusData `json:"data"`
	Meta    SwaggerMeta            `json:"meta"`
}

type ListTeamMembersSuccessResponse struct {
	Success bool               `json:"success" example:"true"`
	Message string             `json:"message" example:"Team members retrieved successfully"`
	Data    ListTeamMembersData `json:"data"`
	Meta    SwaggerMeta        `json:"meta"`
}

type InviteCreatedSuccessResponse struct {
	Success bool              `json:"success" example:"true"`
	Message string            `json:"message" example:"Invitation sent successfully"`
	Data    InviteCreatedData `json:"data"`
	Meta    SwaggerMeta       `json:"meta"`
}

type AcceptInvitationSuccessResponse struct {
	Success bool                 `json:"success" example:"true"`
	Message string               `json:"message" example:"Invitation accepted successfully"`
	Data    AcceptInvitationData `json:"data"`
	Meta    SwaggerMeta          `json:"meta"`
}

type UpdateTeamMemberSuccessResponse struct {
	Success bool                 `json:"success" example:"true"`
	Message string               `json:"message" example:"Team member updated successfully"`
	Data    UpdateTeamMemberData `json:"data"`
	Meta    SwaggerMeta          `json:"meta"`
}

type OperationSuccessNilDataResponse struct {
	Success bool        `json:"success" example:"true"`
	Message string      `json:"message" example:"OK"`
	Data    interface{} `json:"data" swaggertype:"object"`
	Meta    SwaggerMeta `json:"meta"`
}

type ListBankAccountsSuccessResponse struct {
	Success bool               `json:"success" example:"true"`
	Message string             `json:"message" example:"Bank accounts retrieved successfully"`
	Data    ListBankAccountsData `json:"data"`
	Meta    SwaggerMeta        `json:"meta"`
}

type BankAccountCreatedSuccessResponse struct {
	Success bool                 `json:"success" example:"true"`
	Message string               `json:"message" example:"Bank account added successfully"`
	Data    BankAccountCreatedData `json:"data"`
	Meta    SwaggerMeta          `json:"meta"`
}

type ListVendorSettingsSuccessResponse struct {
	Success bool                 `json:"success" example:"true"`
	Message string               `json:"message" example:"Settings retrieved successfully"`
	Data    ListVendorSettingsData `json:"data"`
	Meta    SwaggerMeta          `json:"meta"`
}

type VendorSettingUpdatedSuccessResponse struct {
	Success bool                   `json:"success" example:"true"`
	Message string                 `json:"message" example:"Setting updated successfully"`
	Data    VendorSettingUpdatedData `json:"data"`
	Meta    SwaggerMeta            `json:"meta"`
}

type VendorDashboardSuccessResponse struct {
	Success bool               `json:"success" example:"true"`
	Message string             `json:"message" example:"Dashboard stats retrieved successfully"`
	Data    VendorDashboardData `json:"data"`
	Meta    SwaggerMeta        `json:"meta"`
}

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}
