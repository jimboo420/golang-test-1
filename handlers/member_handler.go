package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"gym-api/db"
	"gym-api/models"
)

// GetMembers returns all members from the database
func GetMembers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.DB.Query("SELECT id, name, email, phone, membership_type, created_at, updated_at FROM members")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var members []models.Member
	for rows.Next() {
		var member models.Member
		err := rows.Scan(&member.ID, &member.Name, &member.Email, &member.Phone, &member.MembershipType, &member.CreatedAt, &member.UpdatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		members = append(members, member)
	}

	json.NewEncoder(w).Encode(members)
}

// GetMember returns a single member by ID
func GetMember(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid member ID", http.StatusBadRequest)
		return
	}

	var member models.Member
	err = db.DB.QueryRow("SELECT id, name, email, phone, membership_type, created_at, updated_at FROM members WHERE id = $1", id).
		Scan(&member.ID, &member.Name, &member.Email, &member.Phone, &member.MembershipType, &member.CreatedAt, &member.UpdatedAt)
	if err != nil {
		http.Error(w, "Member not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(member)
}

// CreateMember creates a new member
func CreateMember(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.CreateMemberRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	var newMember models.Member
	err = db.DB.QueryRow(
		"INSERT INTO members (name, email, phone, membership_type) VALUES ($1, $2, $3, $4) RETURNING id, name, email, phone, membership_type, created_at, updated_at",
		req.Name, req.Email, req.Phone, req.MembershipType,
	).Scan(&newMember.ID, &newMember.Name, &newMember.Email, &newMember.Phone, &newMember.MembershipType, &newMember.CreatedAt, &newMember.UpdatedAt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newMember)
}

// UpdateMember updates an existing member
func UpdateMember(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid member ID", http.StatusBadRequest)
		return
	}

	var req models.UpdateMemberRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	_, err = db.DB.Exec(
		"UPDATE members SET name = $1, email = $2, phone = $3, membership_type = $4, updated_at = CURRENT_TIMESTAMP WHERE id = $5",
		req.Name, req.Email, req.Phone, req.MembershipType, id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var updatedMember models.Member
	err = db.DB.QueryRow("SELECT id, name, email, phone, membership_type, created_at, updated_at FROM members WHERE id = $1", id).
		Scan(&updatedMember.ID, &updatedMember.Name, &updatedMember.Email, &updatedMember.Phone, &updatedMember.MembershipType, &updatedMember.CreatedAt, &updatedMember.UpdatedAt)
	if err != nil {
		http.Error(w, "Member not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(updatedMember)
}

// DeleteMember deletes a member by ID
func DeleteMember(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid member ID", http.StatusBadRequest)
		return
	}

	_, err = db.DB.Exec("DELETE FROM members WHERE id = $1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}