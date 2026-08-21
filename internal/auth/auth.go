package auth

func IsOwner(userID, allowedID int64) bool {
	return userID == allowedID
}
