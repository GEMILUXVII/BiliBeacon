package danmaku

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"

	"github.com/andybalholm/brotli"
)

// 协议常量
const (
	// 数据包头部长度
	HeaderLength = 16

	// 协议版本
	ProtocolNormal    = 0 // 普通JSON
	ProtocolHeartbeat = 1 // 心跳/人气值
	ProtocolZlib      = 2 // zlib压缩
	ProtocolBrotli    = 3 // brotli压缩

	// 操作码
	OpHeartbeat      = 2 // 发送心跳
	OpHeartbeatReply = 3 // 心跳回复(人气值)
	OpMessage        = 5 // 普通消息
	OpAuth           = 7 // 认证请求
	OpAuthReply      = 8 // 认证回复
)

// Packet 数据包结构
type Packet struct {
	PacketLength uint32 // 封包总大小
	HeaderLength uint16 // 头部大小 (固定16)
	ProtocolVer  uint16 // 协议版本
	Operation    uint32 // 操作码
	SequenceID   uint32 // 序列号
	Body         []byte // 数据体
}

// AuthPacket 认证数据包
type AuthPacket struct {
	UID      int64  `json:"uid"`
	RoomID   int64  `json:"roomid"`
	ProtoVer int    `json:"protover"`
	Platform string `json:"platform"`
	Type     int    `json:"type"`
	Key      string `json:"key"`
}

// EncodePacket 编码数据包
func EncodePacket(op uint32, body []byte) []byte {
	packetLen := uint32(HeaderLength + len(body))
	buf := new(bytes.Buffer)

	binary.Write(buf, binary.BigEndian, packetLen)
	binary.Write(buf, binary.BigEndian, uint16(HeaderLength))
	binary.Write(buf, binary.BigEndian, uint16(ProtocolNormal))
	binary.Write(buf, binary.BigEndian, op)
	binary.Write(buf, binary.BigEndian, uint32(1))
	buf.Write(body)

	return buf.Bytes()
}

// EncodeAuthPacket 编码认证数据包
func EncodeAuthPacket(roomID int64, uid int64, token string) []byte {
	auth := AuthPacket{
		UID:      uid,
		RoomID:   roomID,
		ProtoVer: 3, // 使用brotli压缩
		Platform: "web",
		Type:     2,
		Key:      token,
	}
	body, _ := json.Marshal(auth)
	return EncodePacket(OpAuth, body)
}

// EncodeHeartbeatPacket 编码心跳数据包
func EncodeHeartbeatPacket() []byte {
	return EncodePacket(OpHeartbeat, []byte{})
}

// DecodePackets 解码数据包(可能包含多个)
func DecodePackets(data []byte) ([]*Packet, error) {
	var packets []*Packet
	reader := bytes.NewReader(data)

	for reader.Len() >= HeaderLength {
		packet := &Packet{}

		// 读取头部
		binary.Read(reader, binary.BigEndian, &packet.PacketLength)
		binary.Read(reader, binary.BigEndian, &packet.HeaderLength)
		binary.Read(reader, binary.BigEndian, &packet.ProtocolVer)
		binary.Read(reader, binary.BigEndian, &packet.Operation)
		binary.Read(reader, binary.BigEndian, &packet.SequenceID)

		// 读取数据体
		bodyLen := int(packet.PacketLength - uint32(packet.HeaderLength))
		if bodyLen < 0 || bodyLen > reader.Len() {
			break
		}
		packet.Body = make([]byte, bodyLen)
		reader.Read(packet.Body)

		// 解压缩
		switch packet.ProtocolVer {
		case ProtocolZlib:
			decompressed, err := decompressZlib(packet.Body)
			if err != nil {
				return nil, fmt.Errorf("zlib解压失败: %w", err)
			}
			subPackets, err := DecodePackets(decompressed)
			if err != nil {
				return nil, err
			}
			packets = append(packets, subPackets...)
		case ProtocolBrotli:
			decompressed, err := decompressBrotli(packet.Body)
			if err != nil {
				return nil, fmt.Errorf("brotli解压失败: %w", err)
			}
			subPackets, err := DecodePackets(decompressed)
			if err != nil {
				return nil, err
			}
			packets = append(packets, subPackets...)
		default:
			packets = append(packets, packet)
		}
	}

	return packets, nil
}

// decompressZlib 解压zlib数据
func decompressZlib(data []byte) ([]byte, error) {
	reader, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

// decompressBrotli 解压brotli数据
func decompressBrotli(data []byte) ([]byte, error) {
	reader := brotli.NewReader(bytes.NewReader(data))
	return io.ReadAll(reader)
}
