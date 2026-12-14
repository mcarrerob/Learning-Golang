# Learning-Golang

# 🎓 Student Management System

A simple command-line Student Management System developed in Go (Golang).

This project was created as a personal learning exercise to practice Go programming fundamentals, including structs, slices, functions, loops, conditional statements, and file handling.

The application allows users to manage student records and grades through an interactive terminal menu.

## 🚀 Features

- Add new students with automatically generated IDs.
- List all registered students.
- Search for students by name.
- Edit student information (name, surname, age, and grades).
- Delete students with confirmation.
- Add multiple grades to students.
- View student statistics.
- Display grade averages.
- Save and load student records using JSON files.

## 🛠️ Technologies Used

- **Go (Golang)**: Main programming language.
- **JSON**: Local data storage.
- **Git**: Version control.
- **GitHub**: Source code hosting.

## 📦 Installation

### Prerequisites

Go must be installed on your computer.

Download Go from:
https://go.dev/dl/

### Run the application

1. Clone the repository:

   ```bash
   git clone <repository-url>
   ```

2. Navigate to the project directory:

   ```bash
   cd <repository-folder>
   ```

3. Run the application:

   ```bash
   go run main.go
   ```

Replace the placeholders with your repository URL and folder name.

## 💻 Usage

After launching the application, an interactive menu appears.

Users can select an option to:

1. Register a student.
2. Display registered students.
3. Search for a student.
4. Update student information.
5. Delete a student.
6. Add grades.
7. View grade averages.
8. Check the total number of students.
9. Exit the application.

The application stores student information locally in
`students.json`.

## 📂 Data Storage

Student records are stored in JSON format.

Each student contains:

- ID
- Name
- Surname
- Age
- Grades

The application loads existing records when it starts.

Some data modification operations may require additional
persistence improvements in future versions.

## 🗺️ Roadmap / Future Improvements

This project is still under development.

The following improvements are planned for future versions.

### 🔴 Priority 1: Reliability

- [ ] Improve input validation.
- [ ] Prevent invalid ages and grades.
- [ ] Improve error handling.
- [ ] Ensure all modifications are saved automatically.
- [ ] Fix and improve grade average calculations.
- [ ] Handle empty grade lists correctly.
- [ ] Improve student identification using unique IDs.

### 🟡 Priority 2: User Experience

- [ ] Improve terminal menu formatting.
- [ ] Display student information in formatted tables.
- [ ] Add colored terminal messages.
- [ ] Add confirmation messages for important actions.
- [ ] Allow editing multiple student fields in one session.
- [ ] Add student sorting by name, age, or ID.
- [ ] Improve student search functionality.

### 🟢 Priority 3: New Features

- [ ] Calculate individual student averages.
- [ ] Display highest and lowest grades.
- [ ] Add student ranking based on grades.
- [ ] Export student records to CSV.
- [ ] Import student records from CSV.
- [ ] Add subjects or courses to student records.
- [ ] Add filtering by grade or age.

### 🔵 Priority 4: Code Quality

- [ ] Refactor the code into multiple files.
- [ ] Separate data management from the user interface.
- [ ] Add unit tests.
- [ ] Improve documentation.
- [ ] Introduce Go modules.
- [ ] Implement better error handling.

### 🟣 Priority 5: Advanced Development

- [ ] Replace JSON storage with SQLite.
- [ ] Create a REST API using Go.
- [ ] Develop a web interface.
- [ ] Add user authentication.
- [ ] Containerize the application using Docker.

## 📚 Learning Objectives

This project helped me practice:

- Working with Go structs and slices.
- Creating reusable functions.
- Implementing interactive menus.
- Using loops and switch statements.
- Reading and writing JSON files.
- Managing data in memory.
- Using Git and GitHub for version control.

## 📌 Project Status

**Status: Learning project | Development paused**

The current version represents an initial implementation
of a student management system.

Further improvements and new features may be added in
future updates.

## 👩‍💻 Author

**María Carrero**

Personal project developed while learning Go (Golang).