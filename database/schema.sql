-- Script de creación para la base de datos EscuelaDB
IF DB_ID('EscuelaDB') IS NULL
BEGIN
    CREATE DATABASE EscuelaDB;
END;
GO

USE EscuelaDB;
GO

-- Eliminamos tablas si ya existen para facilitar pruebas locales
IF OBJECT_ID('dbo.Estudiantes', 'U') IS NOT NULL
    DROP TABLE dbo.Estudiantes;
IF OBJECT_ID('dbo.Clases', 'U') IS NOT NULL
    DROP TABLE dbo.Clases;
IF OBJECT_ID('dbo.Profesores', 'U') IS NOT NULL
    DROP TABLE dbo.Profesores;
GO

CREATE TABLE dbo.Profesores (
    id_profesor INT IDENTITY(1,1) PRIMARY KEY,
    nombre NVARCHAR(100) NOT NULL,
    apellido NVARCHAR(100) NOT NULL,
    email NVARCHAR(150) NOT NULL UNIQUE
);

CREATE TABLE dbo.Clases (
    id_clase INT IDENTITY(1,1) PRIMARY KEY,
    nombre NVARCHAR(100) NOT NULL,
    descripcion NVARCHAR(255) NULL,
    id_profesor INT NOT NULL,
    CONSTRAINT FK_Clases_Profesor FOREIGN KEY (id_profesor)
        REFERENCES dbo.Profesores(id_profesor)
        ON DELETE CASCADE
        ON UPDATE CASCADE
);

CREATE TABLE dbo.Estudiantes (
    id_estudiante INT IDENTITY(1,1) PRIMARY KEY,
    nombre NVARCHAR(100) NOT NULL,
    apellido NVARCHAR(100) NOT NULL,
    email NVARCHAR(150) NOT NULL UNIQUE,
    id_clase INT NOT NULL,
    CONSTRAINT FK_Estudiantes_Clase FOREIGN KEY (id_clase)
        REFERENCES dbo.Clases(id_clase)
        ON DELETE CASCADE
        ON UPDATE CASCADE
);
GO

-- Datos iniciales solicitados: 5 profesores, 5 clases, 10 estudiantes.
INSERT INTO dbo.Profesores (nombre, apellido, email)
VALUES
('Ana', 'Torres', 'ana.torres@escuela.local'),
('Luis', 'Ramírez', 'luis.ramirez@escuela.local'),
('María', 'Gómez', 'maria.gomez@escuela.local'),
('Carlos', 'Mendoza', 'carlos.mendoza@escuela.local'),
('Patricia', 'Salas', 'patricia.salas@escuela.local');

INSERT INTO dbo.Clases (nombre, descripcion, id_profesor)
VALUES
('Matemática Básica', 'Álgebra y aritmética', 1),
('Historia Universal', 'Civilizaciones y eventos clave', 2),
('Biología I', 'Introducción a la biología', 3),
('Programación en Go', 'Fundamentos de Golang', 4),
('Literatura', 'Análisis de obras clásicas', 5);

INSERT INTO dbo.Estudiantes (nombre, apellido, email, id_clase)
VALUES
('Javier', 'Paredes', 'javier.paredes@escuela.local', 1),
('Lucía', 'Canchari', 'lucia.canchari@escuela.local', 1),
('Mateo', 'Rojas', 'mateo.rojas@escuela.local', 2),
('Sofía', 'Huamán', 'sofia.huaman@escuela.local', 2),
('Valentina', 'Soto', 'valentina.soto@escuela.local', 3),
('Diego', 'López', 'diego.lopez@escuela.local', 3),
('Camila', 'Núñez', 'camila.nunez@escuela.local', 4),
('Sebastián', 'Arce', 'sebastian.arce@escuela.local', 4),
('Isabela', 'Villanueva', 'isabela.villanueva@escuela.local', 5),
('Gabriel', 'Duque', 'gabriel.duque@escuela.local', 5);
GO

