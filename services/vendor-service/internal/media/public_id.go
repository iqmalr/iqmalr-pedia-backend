package media

import (
	"fmt"

	"github.com/google/uuid"
)

const CloudinaryVendorRoot = "iqmalr-pedia/vendors"

func VendorLogoPublicID(vendorID uuid.UUID) string {
	return fmt.Sprintf("%s/%s/logo", CloudinaryVendorRoot, vendorID.String())
}

func VendorBannerPublicID(vendorID uuid.UUID) string {
	return fmt.Sprintf("%s/%s/banner", CloudinaryVendorRoot, vendorID.String())
}
