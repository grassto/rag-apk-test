from sentence_transformers import SentenceTransformer
import logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)
logger.info("✅ 嵌入模型加载成功")
model = SentenceTransformer('./models/bge-m3')
emb_cn = model.encode("今天杭州天气怎么样？")
emb_en = model.encode("How is the weather in Hangzhou today?")
print(emb_cn[:5])   # 正常输出中文向量
print(emb_en[:5])   # 正常输出英文向量