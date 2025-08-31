#!/bin/bash

# Demo Data Creation Script for GoShop
# This script creates sample users, products, and orders for testing

set -e

BASE_URL="http://localhost:8000/api/v1"
USER_TOKEN=""

echo "🎯 Creating demo data for GoShop..."

# Function to make HTTP requests
make_request() {
    local method=$1
    local endpoint=$2
    local data=$3
    local auth_header=""
    
    if [ ! -z "$USER_TOKEN" ]; then
        auth_header="-H 'Authorization: Bearer $USER_TOKEN'"
    fi
    
    if [ ! -z "$data" ]; then
        eval curl -s -X $method "$BASE_URL$endpoint" \
            -H "'Content-Type: application/json'" \
            $auth_header \
            -d "'$data'"
    else
        eval curl -s -X $method "$BASE_URL$endpoint" \
            $auth_header
    fi
}

# 1. Create demo user
echo "👤 Creating demo user..."
USER_RESPONSE=$(make_request POST "/auth/register" '{
    "username": "demouser",
    "email": "demo@goshop.com",
    "password": "password123",
    "first_name": "Demo",
    "last_name": "User",
    "phone": "+1234567890",
    "address": "123 Demo Street, Demo City, DC 12345"
}')

echo "User created: $USER_RESPONSE"

# Extract token from response
USER_TOKEN=$(echo $USER_RESPONSE | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
echo "Token extracted: ${USER_TOKEN:0:20}..."

# 2. Create demo products
echo "📦 Creating demo products..."

PRODUCTS=(
    '{
        "name": "iPhone 15 Pro",
        "description": "Latest iPhone with advanced camera system and titanium design",
        "price": 1199.99,
        "stock": 50,
        "category": "electronics",
        "sku": "IPH15PRO-001",
        "image_url": "https://example.com/iphone15pro.jpg"
    }'
    '{
        "name": "MacBook Air M3",
        "description": "Powerful laptop with M3 chip and all-day battery life",
        "price": 1299.99,
        "stock": 30,
        "category": "electronics",
        "sku": "MBA-M3-001",
        "image_url": "https://example.com/macbook-air-m3.jpg"
    }'
    '{
        "name": "AirPods Pro 2",
        "description": "Active noise cancellation with transparency mode",
        "price": 249.99,
        "stock": 100,
        "category": "electronics",
        "sku": "APP2-001",
        "image_url": "https://example.com/airpods-pro-2.jpg"
    }'
    '{
        "name": "Nike Air Max 270",
        "description": "Comfortable running shoes with air cushioning",
        "price": 129.99,
        "stock": 75,
        "category": "footwear",
        "sku": "NAM270-001",
        "image_url": "https://example.com/nike-air-max-270.jpg"
    }'
    '{
        "name": "Levi'\''s 501 Jeans",
        "description": "Classic straight-fit jeans in premium denim",
        "price": 89.99,
        "stock": 120,
        "category": "clothing",
        "sku": "LEV501-001",
        "image_url": "https://example.com/levis-501.jpg"
    }'
    '{
        "name": "Stanley Tumbler",
        "description": "40oz insulated tumbler for hot and cold drinks",
        "price": 39.99,
        "stock": 200,
        "category": "lifestyle",
        "sku": "STAN40-001",
        "image_url": "https://example.com/stanley-tumbler.jpg"
    }'
    '{
        "name": "The Psychology of Money",
        "description": "Bestselling book about personal finance and investing",
        "price": 16.99,
        "stock": 80,
        "category": "books",
        "sku": "BOOK-POM-001",
        "image_url": "https://example.com/psychology-of-money.jpg"
    }'
    '{
        "name": "Instant Pot Duo 7-in-1",
        "description": "Multi-functional pressure cooker and air fryer",
        "price": 99.99,
        "stock": 45,
        "category": "home",
        "sku": "IP-DUO7-001",
        "image_url": "https://example.com/instant-pot-duo.jpg"
    }'
)

for product in "${PRODUCTS[@]}"; do
    echo "Creating product..."
    PRODUCT_RESPONSE=$(make_request POST "/products" "$product")
    echo "Product created: $PRODUCT_RESPONSE"
    sleep 1
done

# 3. Create demo orders
echo "🛒 Creating demo orders..."

ORDERS=(
    '{
        "product_id": 1,
        "quantity": 1,
        "shipping_address": "123 Demo Street, Demo City, DC 12345",
        "payment_method": "credit_card"
    }'
    '{
        "product_id": 3,
        "quantity": 2,
        "shipping_address": "123 Demo Street, Demo City, DC 12345",
        "payment_method": "paypal"
    }'
    '{
        "product_id": 6,
        "quantity": 1,
        "shipping_address": "123 Demo Street, Demo City, DC 12345",
        "payment_method": "credit_card"
    }'
)

for order in "${ORDERS[@]}"; do
    echo "Creating order..."
    ORDER_RESPONSE=$(make_request POST "/orders" "$order")
    echo "Order created: $ORDER_RESPONSE"
    sleep 1
done

echo ""
echo "✅ Demo data creation completed!"
echo ""
echo "📋 Summary:"
echo "   • 1 demo user created (demo@goshop.com / password123)"
echo "   • 8 products created across different categories"
echo "   • 3 orders created"
echo ""
echo "🔗 Try these endpoints:"
echo "   • GET $BASE_URL/products"
echo "   • GET $BASE_URL/products/search?category=electronics"
echo "   • POST $BASE_URL/auth/login (with demo@goshop.com / password123)"
echo "   • GET $BASE_URL/orders (with authentication)"
echo ""
echo "🎉 Happy testing!"
