#!/usr/bin/env bash

# Test suite for hot-coffee project.
# Requires: curl, jq
#
# Usage:
#   chmod +x test_hot_coffee.sh
#   ./test_hot_coffee.sh
#
# You can override BASE_URL like:
#   BASE_URL="http://localhost:9000" ./test_hot_coffee.sh

set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"

GREEN="\033[0;32m"
RED="\033[0;31m"
NC="\033[0m" # reset color

echo "Using BASE_URL = $BASE_URL"
echo

# Helper to pretty print a section header
section() {
  echo
  echo "================================================================"
  echo ">> $1"
  echo "================================================================"
}

# Generic request helper with PASS/FAIL
# Usage: req METHOD PATH BODY DESC [EXPECTED_STATUS]
req() {
  local method="$1"
  local path="$2"
  local body="${3:-}"
  local desc="${4:-}"
  local expect="${5:-200}"  # default expected HTTP code = 200

  echo
  echo "---- $method $path :: $desc (expect $expect) ----"

  local response
  if [ -n "$body" ]; then
    echo "REQUEST BODY:"
    echo "$body"
    response=$(echo "$body" | curl -s -S -X "$method" "$BASE_URL$path" \
      -H "Content-Type: application/json" \
      -d @- \
      -w "\nHTTP %{http_code}")
  else
    response=$(curl -s -S -X "$method" "$BASE_URL$path" \
      -w "\nHTTP %{http_code}")
  fi

  echo "RESPONSE:"
  echo "$response"

  # Extract HTTP code (last line)
  local code
  code=$(echo "$response" | tail -n1 | awk '{print $2}')

  if [ "$code" = "$expect" ]; then
    echo -e "${GREEN}✓ PASS${NC}"
  else
    echo -e "${RED}✗ FAIL (got $code expected $expect)${NC}"
  fi
}

# POST helper that also captures an ID field from JSON + PASS/FAIL
# Usage: post_and_capture_id OUT_VAR FIELD_NAME BODY PATH DESC [EXPECTED_STATUS]
post_and_capture_id() {
  local __out_var="$1"
  local field="$2"
  local body="$3"
  local path="$4"
  local desc="$5"
  local expect="${6:-201}" # default expected code for POST create = 201

  echo
  echo "---- POST $path :: $desc (expect $expect) ----"
  echo "REQUEST BODY:"
  echo "$body"
  
  local raw
  raw=$(echo "$body" | curl -s -S -X POST "$BASE_URL$path" \
    -H "Content-Type: application/json" \
    -d @- \
    -w "\nHTTP %{http_code}")

  echo "RESPONSE:"
  echo "$raw"

  local code
  code=$(echo "$raw" | tail -n1 | awk '{print $2}')

  if [ "$code" = "$expect" ]; then
    echo -e "${GREEN}✓ PASS${NC}"
  else
    echo -e "${RED}✗ FAIL (got $code expected $expect)${NC}"
  fi

  # Separate JSON body from last line
  local json_part
  json_part=$(printf "%s\n" "$raw" | sed '$d')

  # Extract ID with jq
  local id
  id=$(printf "%s\n" "$json_part" | jq -r ".${field}")

  if [ "$id" = "null" ] || [ -z "$id" ]; then
    echo -e "${RED}✗ FAIL (missing field '${field}' in response body)${NC}"
    exit 1
  fi

  printf -v "$__out_var" '%s' "$id"
  echo "Captured $field = $id"
}

# =========================
# 1. CLEAN BASE STATE
# =========================
section "1. LIST CURRENT DATA (sanity check)"

req GET "/menu" "" "List menu (may be empty)" 200
req GET "/inventory" "" "List inventory (may be empty)" 200
req GET "/orders" "" "List orders (may be empty)" 200

# =========================
# 2. CREATE INVENTORY ITEMS
# =========================
section "2. CREATE INVENTORY ITEMS"

inv_espresso_shot='{
  "ingredient_id": "espresso_shot",
  "name": "Espresso Shot",
  "quantity": 500,
  "unit": "shots"
}'

inv_milk='{
  "ingredient_id": "milk",
  "name": "Milk",
  "quantity": 5000,
  "unit": "ml"
}'

inv_flour='{
  "ingredient_id": "flour",
  "name": "Flour",
  "quantity": 10000,
  "unit": "g"
}'

inv_blueberries='{
  "ingredient_id": "blueberries",
  "name": "Blueberries",
  "quantity": 2000,
  "unit": "g"
}'

inv_sugar='{
  "ingredient_id": "sugar",
  "name": "Sugar",
  "quantity": 5000,
  "unit": "g"
}'

req POST "/inventory" "$inv_espresso_shot" "Add espresso_shot" 201
req POST "/inventory" "$inv_milk" "Add milk" 201
req POST "/inventory" "$inv_flour" "Add flour" 201
req POST "/inventory" "$inv_blueberries" "Add blueberries" 201
req POST "/inventory" "$inv_sugar" "Add sugar" 201

req GET "/inventory" "" "Inventory after initial seed" 200

# =========================
# 3. CREATE MENU ITEMS
# =========================
section "3. CREATE MENU ITEMS"

menu_latte='{
  "product_id": "latte",
  "name": "Caffe Latte",
  "description": "Espresso with steamed milk",
  "price": 3.50,
  "ingredients": [
    { "ingredient_id": "espresso_shot", "quantity": 1 },
    { "ingredient_id": "milk", "quantity": 200 }
  ]
}'

menu_muffin='{
  "product_id": "muffin",
  "name": "Blueberry Muffin",
  "description": "Freshly baked muffin with blueberries",
  "price": 2.00,
  "ingredients": [
    { "ingredient_id": "flour", "quantity": 100 },
    { "ingredient_id": "blueberries", "quantity": 20 },
    { "ingredient_id": "sugar", "quantity": 30 }
  ]
}'

menu_espresso='{
  "product_id": "espresso",
  "name": "Espresso",
  "description": "Strong and bold coffee",
  "price": 2.50,
  "ingredients": [
    { "ingredient_id": "espresso_shot", "quantity": 1 }
  ]
}'

req POST "/menu" "$menu_latte" "Add latte" 201
req POST "/menu" "$menu_muffin" "Add muffin" 201
req POST "/menu" "$menu_espresso" "Add espresso" 201

req GET "/menu" "" "Menu after initial seed" 200

# =========================
# 4. BASIC MENU CRUD TESTS
# =========================
section "4. MENU CRUD TESTS"

req GET "/menu/latte" "" "Get single menu item latte" 200
req GET "/menu/does-not-exist" "" "Get non-existent menu item (should be 404)" 404

menu_latte_updated='{
  "product_id": "latte",
  "name": "Caffe Latte (Large)",
  "description": "Bigger latte",
  "price": 4.00,
  "ingredients": [
    { "ingredient_id": "espresso_shot", "quantity": 2 },
    { "ingredient_id": "milk", "quantity": 250 }
  ]
}'

req PUT "/menu/latte" "$menu_latte_updated" "Update latte" 200

req DELETE "/menu/muffin" "" "Delete muffin" 200
req GET "/menu" "" "Menu after deleting muffin" 200

# =========================
# 5. INVENTORY CRUD TESTS
# =========================
section "5. INVENTORY CRUD TESTS"

req GET "/inventory/milk" "" "Get milk inventory" 200
req GET "/inventory/does-not-exist" "" "Get non-existent inventory (should be 404)" 404

inv_milk_updated='{
  "ingredient_id": "milk",
  "name": "Milk",
  "quantity": 4000,
  "unit": "ml"
}'

req PUT "/inventory/milk" "$inv_milk_updated" "Update milk inventory" 200

req DELETE "/inventory/blueberries" "" "Delete blueberries inventory" 200
req GET "/inventory" "" "Inventory after deleting blueberries" 200

# =========================
# 6. CREATE VALID ORDER (SHOULD SUCCEED)
# =========================
section "6. CREATE VALID ORDER (INVENTORY SHOULD DEDUCT)"

order1_body='{
  "customer_name": "John Doe",
  "items": [
    { "product_id": "espresso", "quantity": 2 },
    { "product_id": "latte", "quantity": 1 }
  ]
}'

order1_id=""
post_and_capture_id order1_id "order_id" "$order1_body" "/orders" "Create order for John Doe" 201

echo "order1_id = $order1_id"

req GET "/orders" "" "List orders after order1" 200
req GET "/orders/$order1_id" "" "Get order1 by ID" 200

req GET "/inventory" "" "Inventory after fulfilling order1 (espresso & latte)" 200

# =========================
# 7. INVENTORY VALIDATION: INSUFFICIENT STOCK
# =========================
section "7. CREATE ORDER WITH INSUFFICIENT INVENTORY (SHOULD FAIL)"

order_big='{
  "customer_name": "Greedy Customer",
  "items": [
    { "product_id": "latte", "quantity": 99999 }
  ]
}'

req POST "/orders" "$order_big" "Expect 400 with insufficient inventory error" 400

# =========================
# 8. ORDER STATUS UPDATE / CLOSE
# =========================
section "8. ORDER UPDATE & CLOSE"

order1_update='{
  "order_id": "'"$order1_id"'",
  "customer_name": "John Doe Jr.",
  "items": [
    { "product_id": "espresso", "quantity": 1 },
    { "product_id": "latte", "quantity": 2 }
  ],
  "status": "open"
}'

req PUT "/orders/$order1_id" "$order1_update" "Update order1 (change items & name)" 200
req POST "/orders/$order1_id/close" "" "Close order1" 200
req GET "/orders/$order1_id" "" "Check order1 is closed" 200

# =========================
# 9. ORDER DELETE & NOT FOUND CASES
# =========================
section "9. DELETE ORDER & NOT FOUND TESTS"

req DELETE "/orders/$order1_id" "" "Delete order1" 200
req GET "/orders/$order1_id" "" "Get deleted order (should be 404)" 404
req DELETE "/orders/non-existent" "" "Delete non-existent order (should be 404)" 404

# =========================
# 10. REPORTS / AGGREGATIONS
# =========================
section "10. REPORTS (TOTAL SALES, POPULAR ITEMS)"

order2_body='{
  "customer_name": "Alice Smith",
  "items": [
    { "product_id": "espresso", "quantity": 1 }
  ]
}'

order3_body='{
  "customer_name": "Bob Johnson",
  "items": [
    { "product_id": "espresso", "quantity": 3 },
    { "product_id": "latte", "quantity": 1 }
  ]
}'

order2_id=""
order3_id=""

post_and_capture_id order2_id "order_id" "$order2_body" "/orders" "Create order2 for Alice" 201
post_and_capture_id order3_id "order_id" "$order3_body" "/orders" "Create order3 for Bob" 201

req POST "/orders/$order2_id/close" "" "Close order2" 200
req POST "/orders/$order3_id/close" "" "Close order3" 200

req GET "/reports/total-sales" "" "Total sales report" 200
req GET "/reports/popular-items" "" "Popular items report" 200

# =========================
# 11. VALIDATION ERROR TESTS (BAD REQUESTS)
# =========================
section "11. VALIDATION / BAD REQUEST TESTS"

bad_order_missing_customer='{
  "items": [
    { "product_id": "espresso", "quantity": 1 }
  ]
}'

bad_order_invalid_quantity='{
  "customer_name": "Test Invalid",
  "items": [
    { "product_id": "espresso", "quantity": -1 }
  ]
}'

bad_menu_missing_name='{
  "product_id": "invalid_item",
  "description": "No name",
  "price": 10.0,
  "ingredients": []
}'

bad_inventory_negative_quantity='{
  "ingredient_id": "bad_ingredient",
  "name": "Bad",
  "quantity": -100,
  "unit": "g"
}'

req POST "/orders" "$bad_order_missing_customer" "Order missing customer_name (should be 400)" 400
req POST "/orders" "$bad_order_invalid_quantity" "Order with negative quantity (should be 400)" 400
req POST "/menu" "$bad_menu_missing_name" "Menu without name (should be 400)" 400
req POST "/inventory" "$bad_inventory_negative_quantity" "Inventory with negative quantity (should be 400)" 400

# =========================
# 12. HELP / USAGE
# =========================
section "12. REMINDER: BINARY USAGE TEST (run manually)"

echo "To test CLI usage manually (outside this script):"
echo "  ./hot-coffee --help"
echo "  ./hot-coffee --port 8080 --dir ./data"
echo
echo -e "${GREEN}Script finished running all HTTP tests.${NC}"
