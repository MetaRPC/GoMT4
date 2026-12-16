package mt4

import (
	"fmt"
	pb "github.com/MetaRPC/GoMT4/package"
)

// Inspect the generated response without opening a terminal.
func ExampleMT4Account_OpenedOrders() {
	data := &pb.OpenedOrdersData{
		OrderInfos: []*pb.OpenedOrderInfo{{}, {}},
	}
	fmt.Println("MT4 order records", len(data.GetOrderInfos()))
	// Output:
	// MT4 order records 2
}
