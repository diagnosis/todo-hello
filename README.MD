Todo API – Frontend Integration Guide

Base URL: http://localhost:8080
Content-Type: application/json
Auth: Bearer JWT (for writes). Reads are public.

Models

Task

{
"id": 1,
"owner_id": 2,
"title": "string",
"description": "string",
"done": false,
"created_at": "2025-09-08T20:10:00Z",
"updated_at": "2025-09-08T20:10:00Z"
}

Error
{ "error": "message" }

Health

GET /healthz
•	✅ Public
•	200 OK

{ "status": "ok" }

Auth

POST /users/register
•	✅ Public
•	Request

{ "email": "me@example.com", "password": "secret123" }

	•	201 Created

{ "email": "me@example.com", "id": 123 }

	•	400 Bad Request – invalid body
	•	409 Conflict – email already used
	•	5xx – server error

POST /users/login
•	✅ Public
•	Request
{ "email": "me@example.com", "password": "secret123" }
•	200 OK
{ "access_token": "<JWT>" }

	•	401 Unauthorized – invalid credentials

Store access_token client-side and send Authorization: Bearer <JWT> for writes.

⸻

Tasks – Public Reads

GET /tasks
•	✅ Public
•	Query: done=true|false (optional)
•	200 OK

{
"tasks": [
{
"id": 1,
"owner_id": 2,
"title": "secure task",
"description": "ok",
"done": false,
"created_at": "2025-09-08T20:10:00Z",
"updated_at": "2025-09-08T20:10:00Z"
}
]
}

	•	400 Bad Request – invalid done value
	•	5xx – server error

GET /tasks/{id}
•	✅ Public
•	200 OK – returns a single Task (see model)
•	404 Not Found – no such task
Tasks – Owner-Only Writes

The backend enforces ownership. Only the task’s owner_id (from your JWT sub) can update/delete. Anyone can read.

POST /tasks
•	🔒 Requires Authorization: Bearer <JWT>
•	Request

{ "title": "new task", "description": "optional" }

	•	201 Created (+ Location: /tasks/{id})

{
"id": 10,
"owner_id": 2,
"title": "new task",
"description": "optional",
"done": false,
"created_at": "2025-09-08T20:10:00Z",
"updated_at": "2025-09-08T20:10:00Z"
}

	•	400 Bad Request – missing/empty title
	•	401 Unauthorized – missing/invalid token
	•	5xx – server error

PATCH /tasks/{id}
•	🔒 Requires Authorization: Bearer <JWT>
•	Request (empty string leaves field unchanged)

{ "title": "updated title", "description": "new description", "done": true }

	•	200 OK – updated Task (see model)
	•	400 Bad Request – invalid body
	•	401 Unauthorized – missing/invalid token
	•	404 Not Found – task not found or not owner
	•	5xx – server error

DELETE /tasks/{id}
•	🔒 Requires Authorization: Bearer <JWT>
•	204 No Content
•	401 Unauthorized – missing/invalid token
•	404 Not Found – task not found or not owner

⸻

Headers to Send (frontend)
•	All JSON requests:
Content-Type: application/json
•	Authenticated requests:
Authorization: Bearer <JWT>

Quick Fetch Examples

Login → store token

const res = await fetch('http://localhost:8080/users/login', {
method: 'POST',
headers: { 'Content-Type': 'application/json' },
body: JSON.stringify({ email, password }),
});
const data = await res.json();
if (!res.ok) throw new Error(data.error || 'login failed');
localStorage.setItem('token', data.access_token);


const res = await fetch('http://localhost:8080/tasks');
const data = await res.json(); // { tasks: Task[] }

const token = localStorage.getItem('token');
const res = await fetch('http://localhost:8080/tasks', {
method: 'POST',
headers: {
'Content-Type': 'application/json',
Authorization: `Bearer ${token}`,
},
body: JSON.stringify({ title: 'My Task', description: 'optional' }),
});
const task = await res.json();

const token = localStorage.getItem('token');
const res = await fetch('http://localhost:8080/tasks/10', {
method: 'PATCH',
headers: {
'Content-Type': 'application/json',
Authorization: `Bearer ${token}`,
},
body: JSON.stringify({ done: true }),
});
const updated = await res.json();

const token = localStorage.getItem('token');
await fetch('http://localhost:8080/tasks/10', {
method: 'DELETE',
headers: { Authorization: `Bearer ${token}` },
});