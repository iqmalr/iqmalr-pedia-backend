#!/usr/bin/env bash
# Reset all seed data from all databases
echo "Resetting all databases..."

docker exec iqmalr-pedia-postgres-1 psql -U postgres -d auth_db -c \
  "DELETE FROM refresh_tokens; DELETE FROM email_verification_tokens; DELETE FROM users;" 2>/dev/null

docker exec iqmalr-pedia-postgres-1 psql -U postgres -d vendor_db -c \
  "DELETE FROM vendor_bank_accounts; DELETE FROM vendor_settings; DELETE FROM vendor_users; DELETE FROM vendor_stores;" 2>/dev/null

docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -c \
  "DELETE FROM product_review_images; DELETE FROM product_reviews; DELETE FROM product_images; DELETE FROM product_variants; DELETE FROM product_attributes; DELETE FROM products; DELETE FROM categories;" 2>/dev/null

docker exec iqmalr-pedia-postgres-1 psql -U postgres -d promotion_db -c \
  "DELETE FROM coupon_usages; DELETE FROM coupons; DELETE FROM banners; DELETE FROM vendor_voucher_usages; DELETE FROM vendor_voucher_products; DELETE FROM vendor_vouchers;" 2>/dev/null

docker exec iqmalr-pedia-postgres-1 psql -U postgres -d transaction_db -c \
  "DELETE FROM stock_reservations; DELETE FROM payment_proofs; DELETE FROM payments; DELETE FROM order_status_histories; DELETE FROM order_items; DELETE FROM orders; DELETE FROM checkout_sessions; DELETE FROM cart_items; DELETE FROM carts;" 2>/dev/null

docker exec iqmalr-pedia-postgres-1 psql -U postgres -d notification_db -c \
  "DELETE FROM notifications; DELETE FROM device_tokens;" 2>/dev/null

echo "All databases reset."
