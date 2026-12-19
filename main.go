package main

import (
	"context"
	"log"
	"time"

	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
)

func main() {
	endpoint := "opc.tcp://192.168.1.24:4840"

	ctx := context.Background()

	client, err := opcua.NewClient(
		endpoint,
		opcua.SecurityMode(ua.MessageSecurityModeNone),
	)
	if err != nil {
		log.Fatalf("ошибка создания клиента: %v", err)
	}
	if err := client.Connect(ctx); err != nil {
		log.Fatalf("ошибка подключения: %v", err)
	}

	nodeMapDI := map[int]string{
		1: "ns=3;s=\"DB_TEST\".\"ProcessValue\"",
	}
	/*nodeMapDO := map[int]string{
		1 : "ns=3;s=\"DO\".\"Tag_out_0\"",
		2 : "ns=3;s=\"DO\".\"Tag_out_1\"",
	}*/

	for i := 0; i < 10; i++ {
		time.Sleep(1 * time.Second)
		nodeId := ua.MustParseNodeID(nodeMapDI[1])
		dataValue := client.Node(nodeId)
		value, err := dataValue.Value(ctx)

		if err != nil {
			log.Fatalf("error: %v", err)
		}

		log.Printf("status %v", value)
	}

	/*req := &ua.WriteRequest{
		NodesToWrite: []*ua.WriteValue{
			{
				NodeID:      ua.MustParseNodeID(nodeMapDI[1]),
				AttributeID: ua.AttributeIDValue,
				Value: &ua.DataValue{
					EncodingMask: ua.DataValueValue,
					Value:        ua.MustVariant(true),
				},
			},
			{
				NodeID:      ua.MustParseNodeID(nodeMapDI[2]),
				AttributeID: ua.AttributeIDValue,
				Value: &ua.DataValue{
					EncodingMask: ua.DataValueValue,
					Value:        ua.MustVariant(true),
				},
			},
		},
	}

	resp, err := client.Write(ctx, req)

	if err != nil {
		log.Fatalf("ошибка записи: %v", err)
	}

	if len(resp.Results) > 0 && resp.Results[0] == ua.StatusOK {
		log.Println("Q0.0 TRUE")
	} else {
		log.Printf("Q0.0 ERROR, STATUS: %v", resp.Results)
	}*/

	time.Sleep(5 * time.Second)

}
