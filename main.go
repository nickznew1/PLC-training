package main

import (
	"context"
	"log"
	"time"

	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/ua"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	endpoint := "opc.tcp://192.168.0.1:4840"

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

	nodeID := "ns=3;s=\"Tag_1\""

	req := &ua.WriteRequest{
		NodesToWrite: []*ua.WriteValue{
			{
				NodeID:      ua.MustParseNodeID(nodeID),
				AttributeID: ua.AttributeIDValue,
				Value: &ua.DataValue{
					Value: ua.MustVariant(true),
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
		log.Printf("Q0.0 ERROR, STATUS: %V", resp.Results)
	}

	time.Sleep(5 * time.Second)

}
