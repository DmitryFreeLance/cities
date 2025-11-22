-- demo.sql - схема и демо-данные для приложения "Города России"

DROP TABLE IF EXISTS cities;
DROP TABLE IF EXISTS city_names;
DROP TABLE IF EXISTS regions;

CREATE TABLE regions (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE city_names (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE cities (
    id SERIAL PRIMARY KEY,
    city_name_id INTEGER NOT NULL REFERENCES city_names(id),
    region_id INTEGER NOT NULL REFERENCES regions(id),
    distance_to_moscow_km INTEGER NOT NULL CHECK (distance_to_moscow_km >= 0),
    population_mln NUMERIC(5,3) NOT NULL CHECK (population_mln >= 0)
);

INSERT INTO regions (name) VALUES
('Москва'),
('Санкт-Петербург'),
('Новосибирская область'),
('Свердловская область'),
('Нижегородская область'),
('Республика Татарстан'),
('Челябинская область'),
('Омская область'),
('Самарская область'),
('Ростовская область'),
('Республика Башкортостан'),
('Красноярский край');

INSERT INTO city_names (name) VALUES
('Москва'),
('Санкт-Петербург'),
('Новосибирск'),
('Екатеринбург'),
('Нижний Новгород'),
('Казань'),
('Челябинск'),
('Омск'),
('Самара'),
('Ростов-на-Дону'),
('Уфа'),
('Красноярск');

INSERT INTO cities (city_name_id, region_id, distance_to_moscow_km, population_mln) VALUES
(1, 1, 0,     12.60),
(2, 2, 635,   5.40),
(3, 3, 2812,  1.63),
(4, 4, 1417,  1.49),
(5, 5, 421,   1.26),
(6, 6, 820,   1.24),
(7, 7, 1490,  1.20),
(8, 8, 2675,  1.17),
(9, 9, 1050,  1.15),
(10,10,1094,  1.13),
(11,11,1160,  1.11),
(12,12,3360,  1.10);
