CREATE TABLE IF NOT EXISTS students (
    id SERIAL PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    last_name VARCHAR(150) NOT NULL,
    middle_name VARCHAR(150),
    faculty VARCHAR(200),
    speciality VARCHAR(200),
    enrollment_date DATE,
    group_name VARCHAR(200),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
    );
ALTER SEQUENCE IF EXISTS students_id_seq RESTART WITH 400100;
