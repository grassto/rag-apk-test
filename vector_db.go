package main

import (
	"context"
	"fmt"
	"log"
	"time"

	qdrant "github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type VectorDB struct {
	client qdrant.CollectionsClient
	conn   *grpc.ClientConn
}

func NewVectorDB() *VectorDB {
	conn, err := grpc.NewClient("localhost:6334", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	return &VectorDB{
		client: qdrant.NewCollectionsClient(conn),
		conn:   conn,
	}
}

func (v *VectorDB) CreateCollection() {
	ctx := context.Background()

	// 尝试删除现有集合（如果存在）
	_, err := v.client.Delete(ctx, &qdrant.DeleteCollection{
		CollectionName: "apk_vectors",
	})
	if err == nil {
		fmt.Println("删除旧向量集合")
		// 等待删除完成
		time.Sleep(2 * time.Second)
	}

	// 创建新集合
	_, err = v.client.Create(ctx, &qdrant.CreateCollection{
		CollectionName: "apk_vectors",
		VectorsConfig: &qdrant.VectorsConfig{
			Config: &qdrant.VectorsConfig_Params{
				Params: &qdrant.VectorParams{
					Size:     1024, // BGE-M3 embedding size
					Distance: qdrant.Distance_Cosine,
				},
			},
		},
	})

	if err != nil {
		log.Fatalf("创建集合失败: %v", err)
	}
	fmt.Println("创建向量集合: apk_vectors")
}

func (v *VectorDB) InsertVector(apkID int, text string, vector []float32, accessScope []string) {
	ctx := context.Background()
	pointsClient := qdrant.NewPointsClient(v.conn)

	// 创建点
	point := &qdrant.PointStruct{
		Id: &qdrant.PointId{
			PointIdOptions: &qdrant.PointId_Num{
				Num: uint64(apkID),
			},
		},
		Vectors: &qdrant.Vectors{
			VectorsOptions: &qdrant.Vectors_Vector{
				Vector: &qdrant.Vector{
					Data: vector,
				},
			},
		},
		Payload: map[string]*qdrant.Value{
			"text":   {Kind: &qdrant.Value_StringValue{StringValue: text}},
			"apk_id": {Kind: &qdrant.Value_IntegerValue{IntegerValue: int64(apkID)}},
			"access_scope": {Kind: &qdrant.Value_ListValue{
				ListValue: &qdrant.ListValue{
					Values: stringValues(accessScope),
				},
			}},
		},
	}

	_, err := pointsClient.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: "apk_vectors",
		Points:         []*qdrant.PointStruct{point},
	})

	if err != nil {
		log.Printf("插入向量失败: %v", err)
	}
}

func stringValues(strs []string) []*qdrant.Value {
	values := make([]*qdrant.Value, len(strs))
	for i, s := range strs {
		values[i] = &qdrant.Value{
			Kind: &qdrant.Value_StringValue{StringValue: s},
		}
	}
	return values
}

func (v *VectorDB) Close() {
	v.conn.Close()
}
