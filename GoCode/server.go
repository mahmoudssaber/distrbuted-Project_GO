package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/go-sql-driver/mysql"
)

var db *sql.DB

type Student struct {
	ID    int64  `json:"ID"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int64  `json:"age"`
	Year  int64  `json:"year"`
}

func main() {
	// Capture connection properties.
	cfg := mysql.Config{
		User:   "root",
		Passwd: "Ssaber_2012",
		Net:    "tcp",
		Addr:   "127.0.0.1:3306",
		DBName: "myGoDatabase",
	}

	// Get a database handle.
	var err error
	db, err = sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal("Error connecting to the database: ", err)
	}
	defer db.Close()

	// Check the connection.
	pingErr := db.Ping()
	if pingErr != nil {
		log.Fatal("Error connecting to the database: ", pingErr)
	}
	fmt.Println("Connected!")

	http.HandleFunc("/students", listStudentsHandler)
	http.HandleFunc("/students/add", addStudentHandler)
	http.HandleFunc("/students/update", updateStudentHandler)
	http.HandleFunc("/students/delete", deleteStudentHandler)

	fmt.Println("Server is listening on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func listStudentsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received request:", r.Method, r.URL.Path)

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := db.Query("SELECT ID, Name, Email, Age, Year FROM Students")
	if err != nil {
		log.Println("Error querying students:", err)
		http.Error(w, "Error querying students", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var student Student
		if err := rows.Scan(&student.ID, &student.Name, &student.Email, &student.Age, &student.Year); err != nil {
			log.Println("Error scanning rows:", err)
			http.Error(w, "Error scanning rows", http.StatusInternalServerError)
			return
		}
		students = append(students, student)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(students)
}

func addStudentHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received request:", r.Method, r.URL.Path)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var student Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		log.Println("Error decoding request body:", err)
		http.Error(w, "Error decoding request body", http.StatusBadRequest)
		return
	}

	_, err := db.Exec("INSERT INTO Students(ID, Name, Email, Age, Year) VALUES (?, ?, ?, ?, ?)",
		student.ID, student.Name, student.Email, student.Age, student.Year)
	if err != nil {
		log.Println("Error inserting student:", err)
		http.Error(w, "Error inserting student", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "Student added successfully")
}

func updateStudentHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received request:", r.Method, r.URL.Path)

	// if r.Method != http.MethodPut {
	// 	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	// 	return
	// }

	var student Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		log.Println("Error decoding request body:", err)
		http.Error(w, "Error decoding request body", http.StatusBadRequest)
		return
	}

	_, err := db.Exec("UPDATE Students SET Name = ?, Email = ?, Age = ?, Year = ? WHERE ID = ?",
		student.Name, student.Email, student.Age, student.Year, student.ID)
	if err != nil {
		log.Println("Error updating student:", err)
		http.Error(w, "Error updating student", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Student updated successfully")
}

func deleteStudentHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received request:", r.Method, r.URL.Path)

	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ID := r.URL.Query().Get("ID")
	if ID == "" {
		log.Println("Student ID not provided")
		http.Error(w, "Student ID not provided", http.StatusBadRequest)
		return
	}

	_, err := db.Exec("DELETE FROM Students WHERE ID = ?", ID)
	if err != nil {
		log.Println("Error deleting student:", err)
		http.Error(w, "Error deleting student", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Student deleted successfully")
}
