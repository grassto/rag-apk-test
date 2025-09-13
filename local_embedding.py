from fastapi import FastAPI, Request, HTTPException
from sentence_transformers import SentenceTransformer
import numpy as np
import logging
import json
from contextlib import asynccontextmanager

model = None

# 设置详细日志
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)

@asynccontextmanager
async def lifespan(app: FastAPI):
    # 启动时加载模型
    global model
    try:
        # 尝试加载模型
        model = SentenceTransformer('./models/bge-m3', device='cpu')
        logger.info("✅ 嵌入模型加载成功")
    except Exception as e:
        logger.error(f"❌ 模型加载失败: {str(e)}")
        raise HTTPException(status_code=500, detail=f"模型加载失败: {str(e)}")
    
    yield
    
    # 关闭时的清理工作（如果需要的话）
    logger.info("应用关闭")

app = FastAPI(lifespan=lifespan)

@app.post("/embed")
async def embed(request: Request):
    try:
        # 1. 获取原始请求体
        body_bytes = await request.body()
        logger.info(f"接收原始请求体 ({len(body_bytes)} 字节)")
        
        # 2. 尝试解码JSON
        try:
            data = await request.json()
        except json.JSONDecodeError:
            # 记录原始请求体以便调试
            logger.error(f"无效的JSON: {body_bytes.decode('utf-8', errors='replace')}")
            return {"error": "无效的JSON格式"}
        
        # 3. 验证数据格式
        if "texts" not in data:
            logger.error(f"缺少 'texts' 字段: {data}")
            return {"error": "请求中缺少 'texts' 字段"}
            
        texts = data["texts"]
        if not isinstance(texts, list) or len(texts) == 0:
            logger.error(f"无效的 'texts' 格式: {texts}")
            return {"error": "'texts' 应该是一个非空字符串列表"}
            
        # 4. 生成嵌入
        logger.info(f"正在处理 {len(texts)} 个文本")
        embeddings = model.encode(texts).tolist()
        logger.info("✅ 嵌入生成成功")
        
        return {"embeddings": embeddings}
        
    except Exception as e:
        logger.exception("处理请求时发生错误")
        return {"error": f"服务器错误: {str(e)}"}

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(
        app, 
        host="0.0.0.0", 
        port=5000,
        log_config={
            "version": 1,
            "formatters": {
                "default": {
                    "()": "uvicorn.logging.DefaultFormatter",
                    "fmt": "%(asctime)s - %(levelprefix)s %(message)s",
                    "use_colors": True,
                },
            },
            "handlers": {
                "default": {
                    "formatter": "default",
                    "class": "logging.StreamHandler",
                    "stream": "ext://sys.stderr",
                },
            },
            "loggers": {
                "uvicorn": {"handlers": ["default"], "level": "INFO"},
                "uvicorn.error": {"level": "INFO"},
                "uvicorn.access": {
                    "handlers": ["default"],
                    "level": "INFO",
                    "propagate": False
                },
                "__main__": {"handlers": ["default"], "level": "INFO", "propagate": False},
            },
        }
    )