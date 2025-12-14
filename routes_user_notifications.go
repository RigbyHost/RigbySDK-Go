package rigbysdk

type NotificationRoutes struct {
	client *Client
}

func NewNotificationRoutes(client *Client) *NotificationRoutes {
	return &NotificationRoutes{client: client}
}

func (r *NotificationRoutes) List() (any, error) {
	return r.client.Call([]string{"rpc", "notifications", "list"}, nil)
}

func (r *NotificationRoutes) MarkAsRead(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "notifications", "markAsRead"}, data)
}

func (r *NotificationRoutes) MarkAllAsRead() (any, error) {
	return r.client.Call([]string{"rpc", "notifications", "markAllAsRead"}, nil)
}

func (r *NotificationRoutes) Delete(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "notifications", "delete"}, data)
}

type UserRoutes struct {
	client *Client
}

func NewUserRoutes(client *Client) *UserRoutes {
	return &UserRoutes{client: client}
}

func (r *UserRoutes) Me() (any, error) {
	return r.client.Call([]string{"rpc", "user", "me"}, nil)
}

func (r *UserRoutes) UpdateProfile(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "user", "updateProfile"}, data)
}

func (r *UserRoutes) ListSessions() (any, error) {
	return r.client.Call([]string{"rpc", "user", "listSessions"}, nil)
}

func (r *UserRoutes) RevokeSession(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "user", "revokeSession"}, data)
}

func (r *UserRoutes) RevokeAllSessions() (any, error) {
	return r.client.Call([]string{"rpc", "user", "revokeAllSessions"}, nil)
}

func (r *UserRoutes) DeleteAccount() (any, error) {
	return r.client.Call([]string{"rpc", "user", "deleteAccount"}, map[string]any{
		"confirmation": "delete",
	})
}
