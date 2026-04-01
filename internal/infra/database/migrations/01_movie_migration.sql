-- DATABASE CREATION
CREATE database movie_rental;
create table salutation (
    id serial primary key,
    salutation_type varchar(5) not null 
);
create Table customers (
    id serial primary key,
    first_name  varchar(50) not null,
    last_name varchar(50),
    physical_address varchar(100),
    salutation_id integer not null,
    foreign key(salutation_id) references salutation(id)
);
CREATE TABLE movies (
    id serial primary key,
    movie_name varchar(255)
);
CREATE TABLE rent (
    id serial primary key,
    customer_id integer not null,
    movie_id integer not null,
    foreign key(customer_id) references customers(id),
    foreign key(movie_id) references movies(id)
);
CREATE INDEX idx_rent_customer_id ON rent (customer_id);
CREATE INDEX idx_rent_movie_id ON rent (movie_id);
-- INSERTING DATA
INSERT INTO salutation(id, salutation_type)
values
    (1, 'Mr.'),
    (2, 'Ms.');
INSERT INTO movies(movie_name)
values
    ('Pirates of the Caribbean'),
    ('Clash of the Titans'),
    ('Forgetting Sarah Marshal'),
    ($$Daddy's Little Girls$$);

INSERT INTO customers(first_name, last_name, physical_address, salutation_id)
values
    (' Janet ', ' Jones ', ' First Street Plot No 4 ', 2),
    (' Robert ', ' Phil ', ' 3rd Street 34 ', 1),
    (' Robert ', ' Phil ', ' 5th Avenue ', 1);

INSERT INTO rent(customer_id, movie_id)
values
    (1, 1),
    (1, 2),
    (2, 3),
    (2, 4),
    (3, 2);


-- QUERY
SELECT concat(c.first_name, ' ', c.last_name) as "FULL NAMES",
    c.physical_address as "PHYSICAL ADDRESS",
    m.movie_name,
    s.salutation_type
from customers c
join salutation s on s.id = c.salutation_id
join rent r on r.customer_id = c.id
join movies m on r.movie_id = m.id
order by c.first_name;