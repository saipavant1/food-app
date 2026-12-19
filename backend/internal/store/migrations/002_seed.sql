-- Seed demo data only when the database is empty.
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM restaurants) THEN
    INSERT INTO restaurants (id, name, cuisine, rating) VALUES
      (1, 'Spice Route', 'Indian', 4.6),
      (2, 'Napoli Slice', 'Italian', 4.4),
      (3, 'Green Bowl', 'Healthy', 4.2);
    PERFORM setval(pg_get_serial_sequence('restaurants', 'id'), 3);

    INSERT INTO menu_items (restaurant_id, name, description, price_cents) VALUES
      (1, 'Butter Chicken', 'Creamy tomato curry with naan', 1299),
      (1, 'Paneer Tikka', 'Char-grilled cottage cheese', 999),
      (2, 'Margherita Pizza', 'San Marzano tomato, mozzarella, basil', 1150),
      (2, 'Tiramisu', 'Classic espresso dessert', 650),
      (3, 'Quinoa Power Bowl', 'Quinoa, avocado, chickpeas, tahini', 1100);
  END IF;
END $$;
