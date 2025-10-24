CREATE TABLE IF NOT EXISTS grades (
                                      id SERIAL PRIMARY KEY,
                                      student_id INTEGER NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    subject_id INTEGER REFERENCES subjects(id) ON DELETE SET NULL,
    teacher_id INTEGER REFERENCES teachers(id) ON DELETE SET NULL,
    grade_value INTEGER NOT NULL,
    type VARCHAR(50),
    grade_date DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
    );

-- индекс для быстрых выборок по студенту и предмету
CREATE INDEX IF NOT EXISTS idx_grades_student_id ON grades (student_id);
CREATE INDEX IF NOT EXISTS idx_grades_subject_id ON grades (subject_id);