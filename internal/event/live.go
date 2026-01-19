package event

import (
	"encoding/json"

	log "github.com/sirupsen/logrus"
)

// StopLiveRoomList 用于表示停止直播的房间 ID 列表，通常用于批量关闭直播间场景。
type StopLiveRoomList struct {
	RoomIdList []int `json:"room_id_list"` // 停止直播的房间 ID 数组
}

// LiveStart 用于表示直播开始事件的数据结构，包含直播间的关键信息。
type LiveStart struct {
	Cmd             string `json:"cmd"`              // 事件类型（如 "LIVE"）
	LiveKey         string `json:"live_key"`         // 直播流密钥
	VoiceBackground string `json:"voice_background"` // 语音直播背景信息
	SubSessionKey   string `json:"sub_session_key"`  // 子会话密钥
	LivePlatform    string `json:"live_platform"`    // 直播平台标识
	LiveModel       int    `json:"live_model"`       // 直播模式（如普通、语音等）
	LiveTime        int    `json:"live_time"`        // 直播开始时间（Unix 时间戳）
	Roomid          int    `json:"roomid"`           // 直播间 ID
}

// LiveStop 用于表示直播停止事件的数据结构，包含直播间停止时的关键信息。
// 通常用于接收和处理直播间关闭的相关事件。
type LiveStop struct {
	Cmd      string `json:"cmd"`        // 事件类型（如 "STOP_LIVE"），用于标识该事件为直播停止
	MsgId    string `json:"msg_id"`     // 消息 ID，唯一标识本条消息
	PIsAck   bool   `json:"p_is_ack"`   // 是否为 ACK 消息，true 表示为确认消息
	PMsgType int    `json:"p_msg_type"` // 消息类型，具体类型含义需结合业务文档
	Roomid   string `json:"roomid"`     // 直播间 ID，标识哪个直播间停止
	Round    int    `json:"round"`      // 轮播状态：1 表示正在轮播，0 表示未轮播，仅在轮播场景下存在
	SendTime int64  `json:"send_time"`  // 消息发送时间，Unix 时间戳，精确到秒
}

// Preparing 用于表示直播准备中事件的数据结构，通常用于直播尚未正式开始的状态。
type Preparing struct {
	Cmd    string `json:"cmd"`    // 事件类型（如 "PREPARING"）
	Roomid string `json:"roomid"` // 直播间 ID
}

// Parse 用于解析直播开始事件的原始 JSON 数据，填充 Live 结构体。
// 参数 data 为原始事件 JSON 字节数据。
func (l *LiveStart) Parse(data []byte) {
	err := json.Unmarshal(data, l)
	if err != nil {
		log.Error("parse live failed")
	}
}

// Parse 用于解析直播停止事件的原始 JSON 数据，填充 LiveStop 结构体。
// 参数 data 为原始事件 JSON 字节数据。
func (l *LiveStop) Parse(data []byte) {
	err := json.Unmarshal(data, l)
	if err != nil {
		log.Error("parse live failed")
	}
}
