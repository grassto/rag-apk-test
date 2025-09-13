from fastapi import FastAPI, Request
from ollama import Client
import logging

app = FastAPI()
client = Client(host='http://localhost:11434')

@app.post("/generate")
async def generate(request: Request):
    data = await request.json()
    prompt = data.get("prompt", "")
    model = data.get("model", "llama3")
    
    if not prompt:
        return {"error": "No prompt provided"}
    
    try:
        response = client.generate(model=model, prompt=prompt)
        return {"response": response['response']}
    except Exception as e:
        logging.error(f"Generation error: {str(e)}")
        return {"error": str(e)}

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=5001)