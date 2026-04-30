package handlers

import (
	"fmt"
	"net/http"
	"strconv"
)

func (h *Handler) LikeComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.Auth.GetUserIDFromSession(r)
	if !ok {
		http.Redirect(w, r, "/log", http.StatusSeeOther)
		return
	}

	commentID, _ := strconv.Atoi(r.FormValue("comment_id"))
	value, _ := strconv.Atoi(r.FormValue("value"))

	_, err := h.DB.Exec(`
		INSERT INTO comment_reactions (user_id, comment_id, value)
		VALUES (?, ?, ?)
		ON CONFLICT(user_id, comment_id)
		DO UPDATE SET value = excluded.value
	`, userID, commentID, value)
	if err != nil {
		fmt.Println("error liking comment:", err)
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