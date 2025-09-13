简单体验一下 RAG 的开发流程

```mermaid
graph TD
    A[Go服务] --> B[本地嵌入服务]
    A --> C[本地LLM服务]
    B --> D[嵌入模型]
    C --> E[LLM模型]
    D -->|HuggingFace| F[text2vec/bge-m3]
    E -->|Ollama| G[Llama3/DeepSeek]
```

## 依赖

- ollama
- mysql
- Qdrant
- python
- golang

**注意：这里的 embedding 模型是提前下载好的放在 models 目录下，国内可以通过 modelscope 加速下载。**
```
pip install modelscope
modelscope download --model sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2 --local_dir ./models/paraphrase-multilingual-MiniLM-L12-v2
```

## 启动

```bash
# 启动向量数据库
docker run -p 6333:6333 -p 6334:6334 qdrant/qdrant

# 启动MySQL数据库
docker run -p 3306:3306 --name mysql \
  -e MYSQL_ROOT_PASSWORD=password \
  -e MYSQL_DATABASE=apk_rag \
  -d mysql:latest

# 启动Ollama服务
ollama serve

# 启动本地嵌入服务
python local_embedding.py

# 启动本地LLM服务
python local_llm.py

# 启动Go服务
go run .
```

## 验证服务
测试嵌入服务：
```bash
curl -X POST http://localhost:5000/embed \
  -H "Content-Type: application/json" \
  -d '{"texts": ["这是一个测试文本"]}'
```

测试LLM服务：
```bash
curl -X POST http://localhost:5001/generate \
  -H "Content-Type: application/json" \
  -d '{"prompt": "解释一下RAG技术", "model": "llama3"}'
```

测试问答：
```bash
curl --location 'http://localhost:8080/query' \
--header 'Content-Type: application/json' \
--data '{"user_id": 1, "question": "我在哪天上传了支付宝"}'
```

## 系统架构
```mermaid
graph LR
    A[客户端] --> B[Go API服务]
    B --> C[本地嵌入服务]
    B --> D[本地LLM服务]
    C --> E[向量数据库]
    D --> F[关系数据库]
    E -->|存储| G[向量数据]
    F -->|存储| H[结构化数据]
    
    subgraph 本地模型服务
        C --> I[嵌入模型]
        D --> J[LLM模型]
    end
    
    subgraph 存储
        E[Qdrant]
        F[MySQL]
    end
```