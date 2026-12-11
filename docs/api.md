# API Reference

POST /api/v1/ingest
- Body: JSON flow
  {
    "SrcIP": "10.0.0.1",
    "DstIP": "8.8.8.8",
    "SrcPort": 1234,
    "DstPort": 80,
    "Proto": "TCP",
    "Bytes": 1024,
    "Packets": 4
  }
- Responses: 200 OK (ingested) or 201 Created (alert created)

GET /api/v1/alerts
- Returns array of alerts

POST /api/v1/policies
- Create a policy
  {"Name":"strict","Threshold":10.0,"Action":"block"}
