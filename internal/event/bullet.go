package event

import (
	"github.com/Akegarasu/blivedm-go/pb"
	"github.com/collamen/bililive-monitor/internal/utils"
	"github.com/gogo/protobuf/proto"
	log "github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
)

const (
	TextBullet     = iota // 普通文本弹幕类型
	EmoticonBullet        // 表情弹幕类型
)

// Bullet 表示一条弹幕消息的数据结构。
type Bullet struct {
	Sender    *User     // 弹幕发送者信息
	Content   string    // 弹幕内容
	Extra     *Extra    // 弹幕附加信息
	Emoticon  *Emoticon // 弹幕表情信息（如有）
	Type      int       // 弹幕类型（如文本、表情）
	Timestamp int64     // 弹幕发送时间戳
	Raw       string    // 原始弹幕数据（JSON 字符串）
}

// Extra 表示弹幕的附加属性。
type Extra struct {
	SendFromMe            bool   `json:"send_from_me"`     // 是否为自己发送
	Mode                  int    `json:"mode"`             // 弹幕模式
	Color                 int    `json:"color"`            // 弹幕颜色
	DmType                int    `json:"dm_type"`          // 弹幕类型
	FontSize              int    `json:"font_size"`        // 字体大小
	PlayerMode            int    `json:"player_mode"`      // 播放器模式
	ShowPlayerType        int    `json:"show_player_type"` // 显示播放器类型
	Content               string `json:"content"`          // 弹幕内容（冗余）
	UserHash              string `json:"user_hash"`        // 用户哈希
	EmoticonUnique        string `json:"emoticon_unique"`  // 表情唯一标识
	BulgeDisplay          int    `json:"bulge_display"`
	RecommendScore        int    `json:"recommend_score"`
	MainStateDmColor      string `json:"main_state_dm_color"`
	ObjectiveStateDmColor string `json:"objective_state_dm_color"`
	Direction             int    `json:"direction"`    // 弹幕方向
	PkDirection           int    `json:"pk_direction"` // PK方向
	QuartetDirection      int    `json:"quartet_direction"`
	AnniversaryCrowd      int    `json:"anniversary_crowd"`
	YeahSpaceType         string `json:"yeah_space_type"`
	YeahSpaceURL          string `json:"yeah_space_url"`
	JumpToURL             string `json:"jump_to_url"`
	SpaceType             string `json:"space_type"` // 空间类型
	SpaceUrl              string `json:"space_url"`  // 空间URL
	// Animation             any    `json:"animation"`
	// Emots                 any    `json:"emots"`
	IsAudited bool   `json:"is_audited"`
	IDStr     string `json:"id_str"`
	// Icon                  any    `json:"icon"`
	ShowReply       bool   `json:"show_reply"`
	ReplyMid        int    `json:"reply_mid"`
	ReplyUname      string `json:"reply_uname"`
	ReplyUnameColor string `json:"reply_uname_color"`
	ReplyIsMystery  bool   `json:"reply_is_mystery"`
	ReplyTypeEnum   int    `json:"reply_type_enum"`
	HitCombo        int    `json:"hit_combo"`
	EsportsJumpURL  string `json:"esports_jump_url"`
}

// Emoticon 表示弹幕中携带的表情信息。
type Emoticon struct {
	BulgeDisplay   int    `json:"bulge_display"`   // 是否突出显示
	EmoticonUnique string `json:"emoticon_unique"` // 表情唯一标识
	Height         int    `json:"height"`          // 表情高度
	InPlayerArea   int    `json:"in_player_area"`  // 是否在播放器区域
	IsDynamic      int    `json:"is_dynamic"`      // 是否为动态表情
	Url            string `json:"url"`             // 表情图片URL
	Width          int    `json:"width"`           // 表情宽度
}

// CommonNoticeDanmaku 表示系统公告类弹幕的数据结构。
type CommonNoticeDanmaku struct {
	ContentSegments []struct {
		FontColor string `json:"font_color"` // 字体颜色
		Text      string `json:"text"`       // 文本内容
		Type      int    `json:"type"`       // 类型
	} `json:"content_segments"`
	Dmscore   int   `json:"dmscore"`   // 弹幕分数
	Terminals []int `json:"terminals"` // 终端类型
}

// User 表示弹幕发送者的用户信息。
type User struct {
	Uid          int    // 用户UID
	Uname        string // 用户昵称
	Admin        bool
	Urank        int
	MobileVerify bool
	Medal        *Medal // 用户勋章信息
	GuardLevel   int
	UserLevel    int64
}

// Medal 表示用户佩戴的粉丝勋章信息。
type Medal struct {
	Name     string // 勋章名称
	Level    int    // 勋章等级
	Color    int
	UpRoomId int
	UpUid    int
	UpName   string // 主播昵称
}

// Parse 解析弹幕原始数据，填充 Bullet 结构体。
// data: 原始弹幕 JSON 数据。
func (b *Bullet) Parse(data []byte) {
	// 将原始字节数据转换为字符串，使用 gjson 获取 info 字段（弹幕详细信息）
	str := utils.BytesToString(data)
	parsed := gjson.Parse(str)
	info := gjson.Get(str, "info")
	b.Raw = str

	// 解析弹幕附加属性 Extra
	ext := new(Extra)
	err := utils.UnmarshalStr(info.Get("0.15.extra").String(), ext)
	if err != nil {
		log.Error("parse bullet extra failed")
	}
	b.Extra = ext

	// 解析弹幕表情信息 Emoticon
	emo := new(Emoticon)
	err = utils.UnmarshalStr(info.Get("0.13").String(), emo)
	if err != nil {
		log.Error("parse bullet emoticon failed")
	}
	b.Emoticon = emo

	// --- 解析弹幕基础信息 ---
	b.Content = info.Get("1").String()   //弹幕内容
	b.Type = int(info.Get("0.12").Int()) // 弹幕类型 (0: 文本, 1: 表情)
	b.Timestamp = info.Get("0.4").Int()  // 弹幕发送时间戳

	// 解析发送者用户信息
	userInfo := info.Get("2")
	medalInfo := info.Get("3")
	b.Sender = &User{
		// 用户基础信息
		Uid:          int(userInfo.Get("0").Int()), // 用户 UID
		Uname:        userInfo.Get("1").String(),   // 用户昵称
		Admin:        userInfo.Get("2").Bool(),     // 是否为房管
		MobileVerify: userInfo.Get("6").Bool(),     // 是否绑定手机
		Urank:        int(userInfo.Get("5").Int()), // 用户排名
		UserLevel:    userInfo.Get("4.0").Int(),    // 用户等级
		GuardLevel:   int(info.Get("7").Int()),     // 舰队等级 (在 info[7] 中)
		// 粉丝勋章信息
		Medal: &Medal{
			Level:    int(medalInfo.Get("0").Int()),  // 勋章等级
			Name:     medalInfo.Get("1").String(),    // 勋章名称
			UpName:   medalInfo.Get("2").String(),    // 勋章对应的主播昵称
			UpRoomId: int(medalInfo.Get("3").Int()),  // 勋章对应的主播房间号
			Color:    int(medalInfo.Get("4").Int()),  // 勋章颜色
			UpUid:    int(medalInfo.Get("12").Int()), // 勋章对应的主播UID
		},
	}

	// --- 处理 dm_v2 字段，获取更精确的弹幕内容 ---
	// B站有时会将弹幕内容（特别是表情）编码后放在 dm_v2 字段
	dmv2Content := parsed.Get("dm_v2").String()
	if dmv2Content != "" {
		// dm_v2 是 Base64 编码的 Protobuf 数据
		decoded, err := utils.B64Decode(dmv2Content)
		if err != nil {
			log.Error("failed to decode dm_v2: ", err)
			return // 解码失败则直接返回，使用 info[1] 的内容
		}

		dmv2 := new(pb.Dm)
		err = proto.Unmarshal(decoded, dmv2)
		if err != nil {
			log.Error("failed to unmarshal dm_v2 protobuf: ", err)
			return // 反序列化失败则直接返回，使用 info[1] 的内容
		}
		b.Content = dmv2.Content
	}
}
