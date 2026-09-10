# YC-Preference
Store user preferences like product filters, language


## API Endpoints
1. Create or Update Filters
POST /preferece/filters
POST /ap1/v1/users/filters
Purpose: Add or update filters for a user.
Request Body:
json
{
  "filters": [
    {
      "filterType": "category",
      "values": ["shirts", "trousers"]
    },
    {
      "filterType": "brand",
      "values": ["Nike", "Prada"]
    },
    {
      "filterType": "variant",
      "values": ["red", "XL"]
    },
    {
      "filterType": "priceRange",
      "range": {
        "min": 200,
        "max": 800,
        "currency": "USD"
      }
    }
  ]
}
Response: 201 Created with the saved preference object.
2. Retrieve Filters
GET /preferece/filters
Purpose: Fetch all filters for a user.
Response:
json
{
  "userId": "12345",
  "filters": [
    { "filterType": "category", "values": ["shirts", "trousers"] },
    { "filterType": "brand", "values": ["Nike", "Prada"] },
    { "filterType": "variant", "values": ["red", "XL"] },
    { "filterType": "priceRange", "range": { "min": 200, "max": 800, "currency": "USD" } }
  ],
  "updatedAt": "2026-05-02T14:20:00Z"
}
3. Delete a Specific Filter
DELETE /preferece/filters/{filterType}
Purpose: Remove a specific filter type (e.g., brand).
Response: 204 No Content.
4. Clear All Filters
DELETE /users/{userId}/filters
Purpose: Remove all filters for a user.
Response: 204 No Content.
