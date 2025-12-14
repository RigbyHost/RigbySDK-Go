package rigbysdk

type GDPSRoutes struct {
	Config    *ConfigRoutes
	Analytics *AnalyticsRoutes
	Gauntlets *GauntletsRoutes
	Levels    *LevelsRoutes
	MapPacks  *MapPacksRoutes
	MasonLab  *MasonLabRoutes
	Music     *MusicRoutes
	Player    *PlayerRoutes
	Players   *PlayersRoutes
	Public    *PublicRoutes
	Quests    *QuestsRoutes
	Roles     *RolesRoutes
	Server    *ServerRoutes
}

func NewGDPSRoutes(client *Client) *GDPSRoutes {
	return &GDPSRoutes{
		Config:    &ConfigRoutes{client: client},
		Analytics: &AnalyticsRoutes{client: client},
		Gauntlets: &GauntletsRoutes{client: client},
		Levels:    &LevelsRoutes{client: client},
		MapPacks:  &MapPacksRoutes{client: client},
		MasonLab:  &MasonLabRoutes{client: client},
		Music:     &MusicRoutes{client: client},
		Player:    NewPlayerRoutes(client),
		Players:   &PlayersRoutes{client: client},
		Public:    &PublicRoutes{client: client},
		Quests:    &QuestsRoutes{client: client},
		Roles:     &RolesRoutes{client: client},
		Server:    &ServerRoutes{client: client},
	}
}

type ConfigRoutes struct {
	client *Client
}

func (r *ConfigRoutes) Get(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "config", "get"}, data)
}

func (r *ConfigRoutes) UpdateChests(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "config", "updateChest"}, data)
}

func (r *ConfigRoutes) UpdateSecurity(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "config", "updateSecurity"}, data)
}

func (r *ConfigRoutes) UpdateServer(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "config", "updateServer"}, data)
}

type AnalyticsRoutes struct {
	client *Client
}

func (r *AnalyticsRoutes) Overview(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "analytics", "overview"}, data)
}

type GauntletsRoutes struct {
	client *Client
}

func (r *GauntletsRoutes) List(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "gauntlets", "list"}, data)
}

func (r *GauntletsRoutes) Create(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "gauntlets", "create"}, data)
}

type LevelsRoutes struct {
	client *Client
}

func (r *LevelsRoutes) Search(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "levels", "search"}, data)
}

func (r *LevelsRoutes) Get(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "levels", "details"}, data)
}

func (r *LevelsRoutes) UpdateMetadata(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "levels", "updateMetadata"}, data)
}

func (r *LevelsRoutes) UpdateMusic(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "levels", "updateMusic"}, data)
}

func (r *LevelsRoutes) UpdateRating(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "levels", "updateRating"}, data)
}

type MapPacksRoutes struct {
	client *Client
}

func (r *MapPacksRoutes) List(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "mappacks", "list"}, data)
}

func (r *MapPacksRoutes) Create(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "mappacks", "create"}, data)
}

type MasonLabRoutes struct {
	client *Client
}

func (r *MasonLabRoutes) Get(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "masonlab", "get"}, data)
}

func (r *MasonLabRoutes) Save(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "masonlab", "save"}, data)
}

type MusicRoutes struct {
	client *Client
}

func (r *MusicRoutes) List(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "music", "list"}, data)
}

func (r *MusicRoutes) CreateFromNewgrounds(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "music", "createFromNewgrounds"}, data)
}

func (r *MusicRoutes) CreateFromURL(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "music", "createFromUrl"}, data)
}

func (r *MusicRoutes) UpdateMetadata(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "music", "updateMetadata"}, data)
}

func (r *MusicRoutes) DeleteAll(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "music", "deleteAll"}, data)
}

func (r *MusicRoutes) ToggleBan(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "music", "toggleBan"}, data)
}

type PlayerSongsRoutes struct {
	client *Client
}

func (r *PlayerSongsRoutes) List(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "player", "songs", "list"}, data)
}

func (r *PlayerSongsRoutes) Create(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "player", "songs", "create"}, data)
}

func (r *PlayerSongsRoutes) CreateFromNewgrounds(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "player", "songs", "createFromNewgrounds"}, data)
}

func (r *PlayerSongsRoutes) CreateFromURL(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "player", "songs", "createFromUrl"}, data)
}

type PlayerRoutes struct {
	client *Client
	Songs  *PlayerSongsRoutes
}

func NewPlayerRoutes(client *Client) *PlayerRoutes {
	return &PlayerRoutes{
		client: client,
		Songs:  &PlayerSongsRoutes{client: client},
	}
}

func (r *PlayerRoutes) Login(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "player", "login"}, data)
}

func (r *PlayerRoutes) Profile(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "player", "profile"}, data)
}

type PlayersRoutes struct {
	client *Client
}

func (r *PlayersRoutes) List(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "players", "list"}, data)
}

func (r *PlayersRoutes) Assign(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "players", "assign"}, data)
}

type PublicRoutes struct {
	client *Client
}

func (r *PublicRoutes) Page(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "public", "page"}, data)
}

type QuestsRoutes struct {
	client *Client
}

func (r *QuestsRoutes) List(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "quests", "list"}, data)
}

func (r *QuestsRoutes) Create(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "quests", "create"}, data)
}

func (r *QuestsRoutes) Remove(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "quests", "remove"}, data)
}

type RolesRoutes struct {
	client *Client
}

func (r *RolesRoutes) List(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "roles", "list"}, data)
}

func (r *RolesRoutes) Create(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "roles", "create"}, data)
}

func (r *RolesRoutes) Update(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "roles", "update"}, data)
}

func (r *RolesRoutes) Remove(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "roles", "delete"}, data)
}

type ServerRoutes struct {
	client *Client
}

func (r *ServerRoutes) ListMembers(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "listMembers"}, data)
}

func (r *ServerRoutes) ListInvites(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "listInvites"}, data)
}

func (r *ServerRoutes) CreateInvite(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "createInvite"}, data)
}

func (r *ServerRoutes) RevokeInvite(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "revokeInvite"}, data)
}

func (r *ServerRoutes) Join(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "join"}, data)
}

func (r *ServerRoutes) UpdateMember(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "updateMember"}, data)
}

func (r *ServerRoutes) RemoveMember(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "removeMember"}, data)
}

func (r *ServerRoutes) Leave(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "leave"}, data)
}

func (r *ServerRoutes) List() (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "list"}, nil)
}

func (r *ServerRoutes) MySrvs() (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "mysrvs"}, nil)
}

func (r *ServerRoutes) CreateSrv(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "createsrv"}, data)
}

func (r *ServerRoutes) DeleteSrv(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "deletesrv"}, data)
}

func (r *ServerRoutes) GetInfo(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "getinfo"}, data)
}

func (r *ServerRoutes) TogglePublic(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "togglePublic"}, data)
}

func (r *ServerRoutes) SubmitExternal(data map[string]any) (any, error) {
	return r.client.Call([]string{"rpc", "gdps", "submitExternal"}, data)
}
