package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	qdrant "github.com/qdrant/go-client/qdrant"
	openai "github.com/sashabaranov/go-openai"
)

type RAGService struct {
	db           *sql.DB
	vectorDB     *VectorDB
	embeddingSvc *EmbeddingService
	openAIClient *openai.Client
	authSvc      *AuthService
}

func NewRAGService(db *sql.DB, vectorDB *VectorDB, embeddingSvc *EmbeddingService, authSvc *AuthService) *RAGService {
	return &RAGService{
		db:           db,
		vectorDB:     vectorDB,
		embeddingSvc: embeddingSvc,
		authSvc:      authSvc,
	}
}

// 添加APK数据并向量化
func (r *RAGService) AddAPK(apkName string, uploaderID int, visibleUnits []int) error {
	// 插入APK记录
	res, err := r.db.Exec(
		"INSERT INTO apks (apk_name, uploader_id, created_at) VALUES (?, ?, NOW())",
		apkName, uploaderID,
	)
	if err != nil {
		return fmt.Errorf("插入APK失败: %w", err)
	}

	apkID, _ := res.LastInsertId()

	// 添加可见单位
	for _, unitID := range visibleUnits {
		_, err := r.db.Exec(
			"INSERT INTO apk_visible_units (apk_id, unit_id) VALUES (?, ?)",
			apkID, unitID,
		)
		if err != nil {
			return fmt.Errorf("添加可见单位失败: %w", err)
		}
	}

	// 获取APK完整信息
	apk, err := r.authSvc.GetAPK(int(apkID))
	if err != nil {
		return err
	}

	// 生成权限标签
	accessScope := r.generateAccessScope(apk, visibleUnits)

	// 创建文本描述
	text := fmt.Sprintf("APK名称: %s\n上传者ID: %d\n上传时间: %s",
		apk.Name, apk.UploaderID, apk.CreatedAt)

	// 获取向量
	vector, err := r.embeddingSvc.GetEmbedding(text)
	if err != nil {
		return err
	}

	// 存储到向量数据库
	r.vectorDB.InsertVector(int(apkID), text, vector, accessScope)

	return nil
}

func (r *RAGService) generateAccessScope(apk *APK, visibleUnits []int) []string {
	accessScope := []string{
		fmt.Sprintf("user:%d", apk.UploaderID),
		"role:admin",
	}

	for _, unitID := range visibleUnits {
		accessScope = append(accessScope, fmt.Sprintf("unit:%d", unitID))
	}

	return accessScope
}

// 处理用户查询
func (r *RAGService) Query(userID int, question string) (string, error) {
	// 获取用户信息
	user, err := r.authSvc.GetUserByID(userID)
	if err != nil {
		return "", err
	}

	// 个性化重写查询
	personalizedQuery := r.personalizeQuery(question, user)
	fmt.Println("personalizedQuery:", personalizedQuery)

	// 获取用户权限上下文
	userAccess := r.getUserAccessContext(user)
	fmt.Println("userAccess:", userAccess)

	// 检索相关APK
	apkIDs, contexts, err := r.retrieveAPKs(personalizedQuery, userAccess)
	if err != nil {
		return "", err
	}

	if len(contexts) == 0 {
		return "没有找到相关信息", nil
	}

	// 生成提示词
	prompt := r.buildPrompt(user, question, contexts)
	fmt.Println("prompt:", prompt)

	// 调用LLM生成答案
	answer, err := r.generateAnswer(prompt)
	if err != nil {
		return "", err
	}

	// 过滤敏感信息
	filteredAnswer := r.filterAnswer(answer, apkIDs, userID)

	return filteredAnswer, nil
}

func (r *RAGService) personalizeQuery(query string, user *User) string {
	if strings.Contains(query, "我") || strings.Contains(query, "我的") {
		return fmt.Sprintf("%s 上传者ID:%d", query, user.ID)
	}

	if strings.Contains(query, "我们单位") {
		return fmt.Sprintf("%s 单位ID:%d", query, user.UnitID)
	}

	return query
}

func (r *RAGService) getUserAccessContext(user *User) []string {
	access := []string{
		fmt.Sprintf("user:%d", user.ID),
		fmt.Sprintf("unit:%d", user.UnitID),
	}

	if user.Role == "admin" {
		access = append(access, "role:admin")
	}

	return access
}

func (r *RAGService) retrieveAPKs(query string, userAccess []string) ([]int, []string, error) {
	// 获取查询向量
	vector, err := r.embeddingSvc.GetEmbedding(query)
	if err != nil {
		return nil, nil, err
	}

	// 构建权限过滤器
	filter := &qdrant.Filter{
		Must: []*qdrant.Condition{
			{
				ConditionOneOf: &qdrant.Condition_Field{
					Field: &qdrant.FieldCondition{
						Key: "access_scope",
						Match: &qdrant.Match{
							MatchValue: &qdrant.Match_Keywords{
								Keywords: &qdrant.RepeatedStrings{
									Strings: userAccess,
								},
							},
						},
					},
				},
			},
		},
	}

	// 在向量数据库中搜索
	ctx := context.Background()
	pointsClient := qdrant.NewPointsClient(r.vectorDB.conn)

	resp, err := pointsClient.Search(ctx, &qdrant.SearchPoints{
		CollectionName: "apk_vectors",
		Vector:         vector,
		Filter:         filter,
		Limit:          3,
		WithPayload: &qdrant.WithPayloadSelector{
			SelectorOptions: &qdrant.WithPayloadSelector_Enable{
				Enable: true,
			},
		},
	})

	if err != nil {
		return nil, nil, fmt.Errorf("向量搜索失败: %w", err)
	}

	var apkIDs []int
	var contexts []string

	for _, result := range resp.GetResult() {
		payload := result.GetPayload()
		if text, ok := payload["text"]; ok {
			contexts = append(contexts, text.GetStringValue())
		}
		if apkID, ok := payload["apk_id"]; ok {
			apkIDs = append(apkIDs, int(apkID.GetIntegerValue()))
		}
	}

	return apkIDs, contexts, nil
}

func (r *RAGService) buildPrompt(user *User, question string, contexts []string) string {
	var contextBuilder strings.Builder
	for i, ctx := range contexts {
		contextBuilder.WriteString(fmt.Sprintf("[上下文 %d]\n%s\n\n", i+1, ctx))
	}

	return fmt.Sprintf(`你是一名APK分析助手，基于以下上下文回答问题：

用户信息:
- 用户ID: %d
- 用户名: %s
- 单位ID: %d
- 角色: %s

相关上下文:
%s

问题: %s

要求:
1. 答案必须基于提供的上下文
2. 不要编造不存在的信息
3. 如果上下文不包含答案，请回答"没有找到相关信息"
4. 使用自然流畅的中文回答`,
		user.ID, user.Username, user.UnitID, user.Role,
		contextBuilder.String(), question)
}
func (r *RAGService) generateAnswer(prompt string) (string, error) {
	// 使用本地LLM服务
	url := "http://localhost:5001/generate"

	requestBody, err := json.Marshal(map[string]interface{}{
		"prompt": prompt,
		"model":  "deepseek-coder:6.7b", // 或 "llama3"
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result struct {
		Response string `json:"response"`
		Error    string `json:"error"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if result.Error != "" {
		return "", fmt.Errorf("LLM error: %s", result.Error)
	}

	return result.Response, nil
}

func (r *RAGService) filterAnswer(answer string, apkIDs []int, userID int) string {
	// 实际应用中应检查每个APK的访问权限
	// 这里简化为直接返回答案
	return answer
}
