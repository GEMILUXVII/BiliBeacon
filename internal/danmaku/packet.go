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

	// 单个数据包(含体)最大长度，防止异常包导致 OOM
	MaxPacketBodySize     = 8 * 1024 * 1024  // 8MB
	MaxDecompressedSize   = 16 * 1024 * 1024 // 16MB
	maxDecompressedSize64 = int64(MaxDecompressedSize + 1)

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
	Buvid    string `json:"buvid,omitempty"`
	ProtoVer int    `json:"protover"`
	Platform string `json:"platform"`
	Type     int    `json:"type"`
	Key      string `json:"key"`
}

// EncodePacket 编码数据包
func EncodePacket(op uint32, body []byte, protocolVer uint16) []byte {
	packetLen := uint32(HeaderLength + len(body))
	buf := new(bytes.Buffer)

	write := func(v interface{}) error {
		return binary.Write(buf, binary.BigEndian, v)
	}

	if err := write(packetLen); err != nil {
		return nil
	}
	if err := write(uint16(HeaderLength)); err != nil {
		return nil
	}
	if err := write(protocolVer); err != nil {
		return nil
	}
	if err := write(op); err != nil {
		return nil
	}
	if err := write(uint32(1)); err != nil {
		return nil
	}
	if _, err := buf.Write(body); err != nil {
		return nil
	}

	return buf.Bytes()
}

// EncodeAuthPacket 编码认证数据包
func EncodeAuthPacket(roomID int64, uid int64, token string, buvid string) []byte {
	auth := AuthPacket{
		UID:      uid,
		RoomID:   roomID,
		Buvid:    buvid,
		ProtoVer: 3, // 使用brotli压缩
		Platform: "web",
		Type:     2,
		Key:      token,
	}
	body, _ := json.Marshal(auth)
	return EncodePacket(OpAuth, body, ProtocolHeartbeat)
}

// EncodeHeartbeatPacket 编码心跳数据包
func EncodeHeartbeatPacket() []byte {
	return EncodePacket(OpHeartbeat, []byte{}, ProtocolHeartbeat)
}

// DecodePackets 解码数据包(可能包含多个)
func DecodePackets(data []byte) ([]*Packet, error) {
	var packets []*Packet
	reader := bytes.NewReader(data)

	for reader.Len() >= HeaderLength {
		packet := &Packet{}

		// 读取头部
		if err := binary.Read(reader, binary.BigEndian, &packet.PacketLength); err != nil {
			return nil, fmt.Errorf("读取包长度失败: %w", err)
		}
		if err := binary.Read(reader, binary.BigEndian, &packet.HeaderLength); err != nil {
			return nil, fmt.Errorf("读取头长度失败: %w", err)
		}
		if err := binary.Read(reader, binary.BigEndian, &packet.ProtocolVer); err != nil {
			return nil, fmt.Errorf("读取协议版本失败: %w", err)
		}
		if err := binary.Read(reader, binary.BigEndian, &packet.Operation); err != nil {
			return nil, fmt.Errorf("读取操作码失败: %w", err)
		}
		if err := binary.Read(reader, binary.BigEndian, &packet.SequenceID); err != nil {
			return nil, fmt.Errorf("读取序列号失败: %w", err)
		}

		// 读取数据体
		bodyLen := int(packet.PacketLength - uint32(packet.HeaderLength))
		if bodyLen < 0 || bodyLen > reader.Len() {
			break
		}
		if bodyLen > MaxPacketBodySize {
			return nil, fmt.Errorf("packet body too large: %d bytes", bodyLen)
		}
		packet.Body = make([]byte, bodyLen)
		if _, err := reader.Read(packet.Body); err != nil {
			return nil, fmt.Errorf("读取包体失败: %w", err)
		}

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
	limited := io.LimitReader(reader, maxDecompressedSize64)
	out, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(out) > MaxDecompressedSize {
		return nil, fmt.Errorf("zlib payload too large: %d bytes", len(out))
	}
	return out, nil
}

// decompressBrotli 解压brotli数据
func decompressBrotli(data []byte) ([]byte, error) {
	reader := brotli.NewReader(bytes.NewReader(data))
	limited := io.LimitReader(reader, maxDecompressedSize64)
	out, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(out) > MaxDecompressedSize {
		return nil, fmt.Errorf("brotli payload too large: %d bytes", len(out))
	}
	return out, nil
}
