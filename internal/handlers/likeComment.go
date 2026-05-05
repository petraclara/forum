package handlers

import (
	// "fmt"
	"net/http"
	"strconv"
	"log"
	"database/sql"
)

func (h *Handler) LikeComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.Auth.GetUserIDFromSession(r)
	if !ok {
		http.Redirect(w, r, "/log", http.StatusSeeOther)
		return
	}

	commentID, _ := strconv.Atoi(r.FormValue("comment_id"))
	value, _ := strconv.Atoi(r.FormValue("value"))

	var existing int

	err := h.DB.QueryRow(
		`SELECT value FROM comment_reactions WHERE user_id= ? AND comment_id = ?`, userID,commentID,).Scan(&existing)

		switch{
		case err == sql.ErrNoRows:
			_,err = h.DB.Exec(
				`INSERT INTO comment_reactions (user_id, comment_id, value) VALUES (?, ?, ?)` ,
				userID, commentID, value,
			)
		case err != nil:
			log.Println("query error:", err)
		
	default:
		if existing == value {
			_,err = h.DB.Exec(
				`DELETE FROM comment_reactions WHERE user_id = ? AND comment_id = ?`,
				userID, commentID,
			)
		}else {
			_,err = h.DB.Exec(
				`UPDATE comment_reactions SET value = ? WHERE user_id = ? AND comment_id = ?`,
				value, userID, commentID,
			)
		}
	}

		if err != nil {
			log.Println("reaction write error: ", err)
		}

		ref := r.Header.Get("Referer")
		if ref == ""{
			ref = "/"
		}


	http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
}

func (h *Handler) getCommentLikes(commentID int) (int, int) {
	var likes, dislikes int

	h.DB.QueryRow(`
		SELECT COUNT(*) FROM comment_reactions 
		WHERE comment_id = ? AND value = 1
	`, commentID).Scan(&likes)

	h.DB.QueryRow(`
		SELECT COUNT(*) FROM comment_reactions 
		WHERE comment_id = ? AND value = -1
	`, commentID).Scan(&dislikes)

	return likes, dislikes
}