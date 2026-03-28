package media

import (
	"fmt"

	"github.com/google/uuid"
)

const CloudinaryProductRoot = "iqmalr-pedia/products"

// ProductImagePublicID stable folder per product + image id (overwrite on re-upload with same id).
func ProductImagePublicID(productID, imageID uuid.UUID) string {
	return fmt.Sprintf("%s/%s/%s", CloudinaryProductRoot, productID.String(), imageID.String())
}
