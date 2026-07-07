-- Sample data for local development. Idempotent: fixed IDs + INSERT IGNORE.

INSERT IGNORE INTO recipes (id, title, description, cuisine, photo_url) VALUES
(1, 'Spaghetti Carbonara', 'Classic Roman pasta with eggs, cheese and guanciale.', 'Italian', 'https://images.unsplash.com/photo-1612874742237-6526221588e3'),
(2, 'Margherita Pizza', 'Neapolitan pizza with tomato, mozzarella and basil.', 'Italian', 'https://images.unsplash.com/photo-1574071318508-1cdbab80d002'),
(3, 'Pho Bo', 'Vietnamese beef noodle soup with aromatic broth.', 'Vietnamese', 'https://images.unsplash.com/photo-1569718212165-3a8278d5f624'),
(4, 'Banh Mi', 'Vietnamese baguette sandwich with pork and pickled vegetables.', 'Vietnamese', 'https://images.unsplash.com/photo-1600454309261-3dc9b7597637'),
(5, 'Pad Thai', 'Stir-fried rice noodles with shrimp, egg and tamarind sauce.', 'Thai', 'https://images.unsplash.com/photo-1559314809-0d155014e29e'),
(6, 'Green Curry Chicken', 'Creamy Thai green curry with chicken and eggplant.', 'Thai', 'https://images.unsplash.com/photo-1455619452474-d2be8b1e70cd'),
(7, 'Chicken Tikka Masala', 'Grilled chicken in a spiced creamy tomato sauce.', 'Indian', 'https://images.unsplash.com/photo-1565557623262-b51c2513a641'),
(8, 'Caprese Salad', 'Tomato, mozzarella and basil with olive oil.', 'Italian', 'https://images.unsplash.com/photo-1608897013039-887f21d8c804'),
(9, 'Tom Yum Soup', 'Hot and sour Thai soup with shrimp and lemongrass.', 'Thai', 'https://images.unsplash.com/photo-1548943487-a2e4e43b4853'),
(10, 'Butter Chicken', 'Tender chicken in a rich buttery tomato gravy.', 'Indian', 'https://images.unsplash.com/photo-1603894584373-5ac82b2ae398');

INSERT IGNORE INTO ingredients (id, name) VALUES
(1, 'spaghetti'), (2, 'egg'), (3, 'pecorino cheese'), (4, 'guanciale'),
(5, 'tomato'), (6, 'mozzarella'), (7, 'basil'), (8, 'pizza dough'),
(9, 'rice noodles'), (10, 'beef'), (11, 'onion'), (12, 'fish sauce'),
(13, 'baguette'), (14, 'pork'), (15, 'pickled carrot'), (16, 'shrimp'),
(17, 'tamarind paste'), (18, 'peanut'), (19, 'chicken'), (20, 'coconut milk'),
(21, 'green curry paste'), (22, 'eggplant'), (23, 'yogurt'), (24, 'garam masala'),
(25, 'olive oil'), (26, 'lemongrass'), (27, 'lime'), (28, 'butter'), (29, 'cream');

INSERT IGNORE INTO recipe_ingredients (recipe_id, ingredient_id, quantity) VALUES
-- Spaghetti Carbonara
(1, 1, '400g'), (1, 2, '4'), (1, 3, '100g'), (1, 4, '150g'),
-- Margherita Pizza
(2, 8, '1 ball'), (2, 5, '200g'), (2, 6, '125g'), (2, 7, '1 bunch'), (2, 25, '2 tbsp'),
-- Pho Bo
(3, 9, '300g'), (3, 10, '400g'), (3, 11, '2'), (3, 12, '3 tbsp'),
-- Banh Mi
(4, 13, '1'), (4, 14, '200g'), (4, 15, '100g'), (4, 12, '1 tbsp'),
-- Pad Thai
(5, 9, '250g'), (5, 16, '200g'), (5, 2, '2'), (5, 17, '2 tbsp'), (5, 18, '50g'),
-- Green Curry Chicken
(6, 19, '500g'), (6, 20, '400ml'), (6, 21, '3 tbsp'), (6, 22, '2'),
-- Chicken Tikka Masala
(7, 19, '600g'), (7, 23, '150g'), (7, 24, '2 tbsp'), (7, 5, '400g'), (7, 29, '100ml'),
-- Caprese Salad
(8, 5, '3'), (8, 6, '200g'), (8, 7, '1 bunch'), (8, 25, '3 tbsp'),
-- Tom Yum Soup
(9, 16, '300g'), (9, 26, '2 stalks'), (9, 27, '2'), (9, 12, '2 tbsp'),
-- Butter Chicken
(10, 19, '600g'), (10, 28, '100g'), (10, 5, '300g'), (10, 29, '150ml');

INSERT IGNORE INTO recipe_steps (recipe_id, step_no, instruction) VALUES
(1, 1, 'Boil spaghetti in salted water until al dente.'),
(1, 2, 'Fry guanciale until crispy.'),
(1, 3, 'Whisk eggs with grated pecorino.'),
(1, 4, 'Toss hot pasta with guanciale, then the egg mixture off heat. Serve.'),
(2, 1, 'Stretch the pizza dough into a round.'),
(2, 2, 'Spread crushed tomatoes and top with mozzarella.'),
(2, 3, 'Bake at maximum heat until blistered; finish with basil and olive oil.'),
(3, 1, 'Simmer beef bones with charred onion and spices for the broth.'),
(3, 2, 'Cook rice noodles and slice the beef thinly.'),
(3, 3, 'Assemble bowls and ladle over hot broth; season with fish sauce.'),
(4, 1, 'Split and toast the baguette.'),
(4, 2, 'Fill with roasted pork, pickled carrot and herbs.'),
(4, 3, 'Drizzle with seasoned fish sauce and serve.'),
(5, 1, 'Soak rice noodles in warm water until pliable.'),
(5, 2, 'Stir-fry shrimp, push aside and scramble the eggs.'),
(5, 3, 'Add noodles and tamarind sauce; toss well.'),
(5, 4, 'Top with crushed peanuts and serve with lime.'),
(6, 1, 'Fry green curry paste in coconut cream until fragrant.'),
(6, 2, 'Add chicken and cook until sealed.'),
(6, 3, 'Pour in coconut milk, add eggplant and simmer until tender.'),
(7, 1, 'Marinate chicken in yogurt and spices, then grill.'),
(7, 2, 'Simmer tomatoes with garam masala into a sauce.'),
(7, 3, 'Add grilled chicken and cream; simmer and serve.'),
(8, 1, 'Slice tomatoes and mozzarella.'),
(8, 2, 'Layer with basil leaves, season and drizzle with olive oil.'),
(9, 1, 'Simmer lemongrass, galangal and lime leaves in stock.'),
(9, 2, 'Add shrimp and mushrooms; cook briefly.'),
(9, 3, 'Season with fish sauce, lime juice and chili.'),
(10, 1, 'Marinate and grill the chicken.'),
(10, 2, 'Cook tomatoes with butter and spices into a gravy.'),
(10, 3, 'Add chicken and cream; simmer gently and serve with naan.');
