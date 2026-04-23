-- Tạo bảng Lớp học
CREATE TABLE IF NOT EXISTS "classes" (
    "class_id" SERIAL PRIMARY KEY,
    "class_name" VARCHAR(50) NOT NULL
);

-- Tạo bảng Phụ huynh
CREATE TABLE IF NOT EXISTS "parents" (
    "parent_id" SERIAL PRIMARY KEY,
    "parent_name" VARCHAR(100) NOT NULL,
    "phone_number" VARCHAR(15) UNIQUE NOT NULL,
    "address" TEXT
);

-- Tạo bảng Học sinh
CREATE TABLE IF NOT EXISTS "students" (
    "student_id" SERIAL PRIMARY KEY,
    "full_name" VARCHAR(100) NOT NULL,
    "class_id" INTEGER REFERENCES "classes"("class_id"),
    "parent_id" INTEGER REFERENCES "parents"("parent_id"),
    "dob" DATE
);

-- Tạo bảng Nhân viên
CREATE TABLE IF NOT EXISTS "staffs" (
    "staff_id" SERIAL PRIMARY KEY,
    "full_name" VARCHAR(100) NOT NULL,
    "role" VARCHAR(50),
    "phone_number" VARCHAR(15) UNIQUE NOT NULL
);