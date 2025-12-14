package rigbysdk

type RigbySDK struct {
	Client        *Client
	GDPS          *GDPSRoutes
	Notifications *NotificationRoutes
	User          *UserRoutes
}

func New(token string, opts ...Option) *RigbySDK {
	client := NewClient(token, opts...)
	return &RigbySDK{
		Client:        client,
		GDPS:          NewGDPSRoutes(client),
		Notifications: NewNotificationRoutes(client),
		User:          NewUserRoutes(client),
	}
}
