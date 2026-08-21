SELECT p.name, p.url, h.price, h.scraped_at
FROM products p
JOIN price_history h ON p.id = h.product_id;