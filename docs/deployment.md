# Deployment Notes

- Use a production DB (Postgres, MySQL) by setting DB_DSN.
- Replace the ai.Scorer with a model backed by TensorFlow/ONNX or a remote inference service.
- Add authentication, rate limiting, and observability integrations for production.
