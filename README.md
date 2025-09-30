# RFC UAT Management System - API Testing Guide (Components 1-8)

## 🚀 **Quick Start Testing Guide**

### **Prerequisites**
- Server running on: `http://localhost:8080`
- Postman installed
- Database seeded with default users

### **Default User Accounts** 
| Username | Password | Roles |
|----------|----------|-------|
| `admin` | `password` | koordinator_psid, kapokja |
| `siti.rahayu` | `password` | koordinator_psid |
| `ahmad.wijaya` | `password` | pic, developer |
| `dewi.lestari` | `password` | qa |
| `budi.santoso` | `password` | operator_unit_probis |
| `wahyu.firdaus` | `password` | pimpinan_unit_probis |

---

## 📋 **COMPONENT 1: Setup Environment & Database**

### **Test 1.1: Health Check**
```http
GET http://localhost:8080/health
```

**Expected Response:**
```json
{
  "service": "RFC UAT Management System",
  "status": "healthy",
  "version": "1.0.0"
}
```

### **Test 1.2: Database Connection Test**
```http
GET http://localhost:8080/api/v1/public/lookup/departments
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Departments retrieved successfully",
  "data": [
    {
      "id": "uuid-here",
      "name": "PSID",
      "code": "PSID",
      "description": "Pusat Sistem Informasi dan Database"
    }
  ]
}
```

---

## 🔐 **COMPONENT 2: Authentication & RBAC**

### **Test 2.1: User Login**
```http
POST http://localhost:8080/api/v1/public/auth/login
Content-Type: application/json

{
    "username": "admin",
    "password": "password"
}
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "refresh-token-here",
    "user": {
      "id": "user-id-uuid",
      "username": "admin",
      "email": "admin@kemenpan.go.id",
      "full_name": "Administrator",
      "roles": ["koordinator_psid", "kapokja"],
      "department_name": "PSID"
    },
    "expires_at": "2025-09-26T09:00:00Z"
  }
}
```

### **Test 2.2: Get User Profile** (Requires Token)
```http
GET http://localhost:8080/api/v1/users/profile
Authorization: Bearer YOUR_TOKEN_HERE
```

**Expected Response:**
```json
{
  "success": true,
  "message": "User profile retrieved successfully",
  "data": {
    "id": "user-id-uuid",
    "username": "admin",
    "email": "admin@kemenpan.go.id",
    "full_name": "Administrator",
    "phone": "081234567890",
    "department_name": "PSID",
    "employee_id": "ADM001",
    "roles": ["koordinator_psid", "kapokja"],
    "is_active": true,
    "last_login": "2025-09-25T09:00:00Z"
  }
}
```

### **Test 2.3: Get User Roles**
```http
GET http://localhost:8080/api/v1/users/roles
Authorization: Bearer YOUR_TOKEN_HERE
```

### **Test 2.4: Logout**
```http
POST http://localhost:8080/api/v1/public/auth/logout
Authorization: Bearer YOUR_TOKEN_HERE
```

---

## 📊 **COMPONENT 3: Basic Project & Task Management**

### **Test 3.1: Get All Tasks**
```http
GET http://localhost:8080/api/v1/tasks
Authorization: Bearer YOUR_TOKEN_HERE
```

**Query Parameters:**
- `page=1` (optional)
- `limit=10` (optional)
- `status=TODO|IN_PROGRESS|COMPLETED` (optional)
- `assigned_to=user-id` (optional)

### **Test 3.2: Create New Task**
```http
POST http://localhost:8080/api/v1/tasks
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "title": "Test Task Creation",
    "description": "Testing task management system",
    "priority": "high",
    "estimated_hours": 8,
    "assigned_to_id": "user-id-uuid",
    "due_date": "2025-09-30T17:00:00Z",
    "tags": ["testing", "api"]
}
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Task created successfully",
  "data": {
    "id": "task-id-uuid",
    "title": "Test Task Creation",
    "description": "Testing task management system",
    "status": "TODO",
    "priority": "high",
    "progress_percentage": 0,
    "estimated_hours": 8,
    "actual_hours": 0,
    "assigned_to_id": "user-id-uuid",
    "assigned_to_name": "Administrator",
    "created_by_id": "creator-id-uuid",
    "due_date": "2025-09-30T17:00:00Z",
    "tags": ["testing", "api"],
    "created_at": "2025-09-25T09:00:00Z"
  }
}
```

### **Test 3.3: Get Task by ID**
```http
GET http://localhost:8080/api/v1/tasks/{task-id}
Authorization: Bearer YOUR_TOKEN_HERE
```

### **Test 3.4: Update Task**
```http
PUT http://localhost:8080/api/v1/tasks/{task-id}
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "title": "Updated Task Title",
    "status": "IN_PROGRESS",
    "progress_percentage": 50,
    "actual_hours": 4
}
```

### **Test 3.5: Update Task Progress**
```http
POST http://localhost:8080/api/v1/tasks/{task-id}/progress
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "progress_percentage": 75,
    "actual_hours": 6,
    "notes": "Good progress, almost completed"
}
```

### **Test 3.6: Delete Task**
```http
DELETE http://localhost:8080/api/v1/tasks/{task-id}
Authorization: Bearer YOUR_TOKEN_HERE
```

---

## 📈 **COMPONENT 4: Initial Dashboard & RFC Form Draft**

### **Test 4.1: Get Dashboard Statistics**
```http
GET http://localhost:8080/api/v1/dashboard/stats
Authorization: Bearer YOUR_TOKEN_HERE
```

**Expected Response:**
```json
{
  "success": true,
  "message": "Dashboard statistics retrieved successfully",
  "data": {
    "rfc_stats": {
      "total": 4,
      "by_status": [
        {"status": "DRAFT", "count": 1},
        {"status": "SUBMITTED", "count": 2},
        {"status": "APPROVED", "count": 1}
      ]
    },
    "task_stats": {
      "total": 8,
      "by_status": [
        {"status": "TODO", "count": 3},
        {"status": "IN_PROGRESS", "count": 3},
        {"status": "COMPLETED", "count": 2}
      ]
    },
    "uat_stats": {
      "total": 2,
      "by_status": [
        {"status": "PLANNED", "count": 1},
        {"status": "IN_PROGRESS", "count": 1}
      ]
    }
  }
}
```

### **Test 4.2: Get Recent RFCs**
```http
GET http://localhost:8080/api/v1/dashboard/recent-rfcs
Authorization: Bearer YOUR_TOKEN_HERE
```

### **Test 4.3: Get My Tasks**
```http
GET http://localhost:8080/api/v1/dashboard/my-tasks
Authorization: Bearer YOUR_TOKEN_HERE
```

---

## 📝 **COMPONENT 5: Submit & Review RFC**

### **Test 5.1: Get All RFCs**
```http
GET http://localhost:8080/api/v1/rfcs
Authorization: Bearer YOUR_TOKEN_HERE
```

**Query Parameters:**
- `page=1` (optional)
- `limit=10` (optional)
- `status=DRAFT|SUBMITTED|UNDER_REVIEW|APPROVED|REJECTED` (optional)
- `priority=low|medium|high|critical` (optional)

### **Test 5.2: Create New RFC**
```http
POST http://localhost:8080/api/v1/rfcs
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "title": "Test RFC - System Enhancement",
    "description": "Testing RFC creation and workflow system",
    "business_justification": "Improve system efficiency and user experience",
    "impact_analysis": "Medium impact on current operations",
    "risk_assessment": "Low risk with proper testing",
    "implementation_plan": "Phase 1: Development (2 weeks)\nPhase 2: Testing (1 week)\nPhase 3: Deployment (3 days)",
    "rollback_plan": "Database rollback script prepared\nPrevious version backup available",
    "priority": "medium",
    "estimated_hours": 40,
    "requested_implementation_date": "2025-10-15T09:00:00Z"
}
```

**Expected Response:**
```json
{
  "success": true,
  "message": "RFC created successfully",
  "data": {
    "id": "rfc-id-uuid",
    "rfc_number": "RFC-2025-001",
    "title": "Test RFC - System Enhancement",
    "description": "Testing RFC creation and workflow system",
    "status": "DRAFT",
    "priority": "medium",
    "estimated_hours": 40,
    "created_by_id": "user-id-uuid",
    "created_by_name": "Administrator",
    "department_name": "PSID",
    "application_name": null,
    "requested_implementation_date": "2025-10-15T09:00:00Z",
    "created_at": "2025-09-25T09:00:00Z"
  }
}
```

### **Test 5.3: Get RFC by ID**
```http
GET http://localhost:8080/api/v1/rfcs/{rfc-id}
Authorization: Bearer YOUR_TOKEN_HERE
```

### **Test 5.4: Update RFC**
```http
PUT http://localhost:8080/api/v1/rfcs/{rfc-id}
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "title": "Updated RFC Title",
    "priority": "high",
    "estimated_hours": 50
}
```

### **Test 5.5: Add RFC Comment**
```http
POST http://localhost:8080/api/v1/rfcs/{rfc-id}/comments
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "comment": "This RFC looks good. I suggest adding more details on the testing phase."
}
```

### **Test 5.6: Get RFC Comments**
```http
GET http://localhost:8080/api/v1/rfcs/{rfc-id}/comments
Authorization: Bearer YOUR_TOKEN_HERE
```

### **Test 5.7: Get RFC Status History**
```http
GET http://localhost:8080/api/v1/rfcs/{rfc-id}/history
Authorization: Bearer YOUR_TOKEN_HERE
```

---

## ✅ **COMPONENT 6: Approval & Modification Request**

### **Test 6.1: Update RFC Status**
```http
POST http://localhost:8080/api/v1/rfcs/{rfc-id}/status
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "status": "SUBMITTED",
    "notes": "RFC submitted for review"
}
```

**Available Status Transitions:**
- `DRAFT` → `SUBMITTED`
- `SUBMITTED` → `UNDER_REVIEW`
- `UNDER_REVIEW` → `APPROVED` | `REJECTED`
- `APPROVED` → `IMPLEMENTED`
- Any status → `CANCELLED`

### **Test 6.2: Approve RFC**
```http
POST http://localhost:8080/api/v1/rfcs/{rfc-id}/status
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "status": "APPROVED",
    "notes": "RFC approved for implementation. Please proceed with development.",
    "approved_implementation_date": "2025-10-20T09:00:00Z"
}
```

### **Test 6.3: Request Modification**
```http
POST http://localhost:8080/api/v1/rfcs/{rfc-id}/status
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "status": "SUBMITTED",
    "notes": "Modification requested: Please add more details on security considerations and update the risk assessment."
}
```

### **Test 6.4: Reject RFC**
```http
POST http://localhost:8080/api/v1/rfcs/{rfc-id}/status
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "status": "REJECTED",
    "notes": "RFC rejected due to insufficient business justification and high implementation cost."
}
```

---

## 📅 **COMPONENT 7: Schedule & Conduct Meeting (UAT Sessions)**

### **Test 7.1: Get All UAT Sessions**
```http
GET http://localhost:8080/api/v1/uat/sessions
Authorization: Bearer YOUR_TOKEN_HERE
```

### **Test 7.2: Create New UAT Session**
```http
POST http://localhost:8080/api/v1/uat/sessions
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "name": "RFC-2025-001 UAT Session",
    "description": "User Acceptance Testing for System Enhancement RFC",
    "rfc_id": "rfc-id-uuid",
    "scheduled_date": "2025-10-25T10:00:00Z",
    "duration_hours": 4,
    "location": "Meeting Room A / Virtual",
    "session_type": "functional",
    "participants": [
        {
            "user_id": "user-id-1",
            "role": "tester"
        },
        {
            "user_id": "user-id-2", 
            "role": "facilitator"
        }
    ]
}
```

**Expected Response:**
```json
{
  "success": true,
  "message": "UAT session created successfully",
  "data": {
    "id": "uat-session-id",
    "name": "RFC-2025-001 UAT Session",
    "description": "User Acceptance Testing for System Enhancement RFC",
    "rfc_id": "rfc-id-uuid",
    "rfc_title": "Test RFC - System Enhancement",
    "status": "PLANNED",
    "scheduled_date": "2025-10-25T10:00:00Z",
    "duration_hours": 4,
    "location": "Meeting Room A / Virtual",
    "session_type": "functional",
    "created_by_name": "Administrator",
    "participants_count": 2,
    "created_at": "2025-09-25T09:00:00Z"
  }
}
```

### **Test 7.3: Get UAT Session by ID**
```http
GET http://localhost:8080/api/v1/uat/sessions/{session-id}
Authorization: Bearer YOUR_TOKEN_HERE
```

### **Test 7.4: Update UAT Session**
```http
PUT http://localhost:8080/api/v1/uat/sessions/{session-id}
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "status": "IN_PROGRESS",
    "actual_start_time": "2025-10-25T10:00:00Z",
    "notes": "UAT session started on time. All participants present."
}
```

### **Test 7.5: Add Test Case to UAT Session**
```http
POST http://localhost:8080/api/v1/uat/sessions/{session-id}/test-cases
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "name": "User Login Functionality Test",
    "description": "Test user login with various scenarios",
    "test_steps": [
        "1. Open login page",
        "2. Enter valid credentials",
        "3. Click login button",
        "4. Verify successful login"
    ],
    "expected_result": "User should be successfully logged in and redirected to dashboard",
    "priority": "high",
    "test_type": "functional"
}
```

### **Test 7.6: Get Test Cases for UAT Session**
```http
GET http://localhost:8080/api/v1/uat/sessions/{session-id}/test-cases
Authorization: Bearer YOUR_TOKEN_HERE
```

---

## 📋 **COMPONENT 8: Recap & Send Meeting Results**

### **Test 8.1: Update Test Case Result**
```http
PUT http://localhost:8080/api/v1/uat/test-cases/{test-case-id}
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "status": "PASSED",
    "actual_result": "User successfully logged in and redirected to dashboard as expected",
    "execution_notes": "Test executed smoothly. No issues found.",
    "execution_date": "2025-10-25T11:30:00Z",
    "executed_by_id": "user-id-uuid"
}
```

### **Test 8.2: Add Evidence/Attachment**
```http
POST http://localhost:8080/api/v1/uat/sessions/{session-id}/evidence
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: multipart/form-data

file: [screenshot.png]
description: "Login test successful screenshot"
test_case_id: "test-case-id-uuid"
```

### **Test 8.3: Complete UAT Session**
```http
PUT http://localhost:8080/api/v1/uat/sessions/{session-id}
Authorization: Bearer YOUR_TOKEN_HERE
Content-Type: application/json

{
    "status": "COMPLETED",
    "actual_end_time": "2025-10-25T14:00:00Z",
    "overall_result": "PASSED",
    "summary": "All test cases executed successfully. System ready for production deployment.",
    "recommendations": "Recommend proceeding with production deployment on scheduled date.",
    "follow_up_actions": [
        "Prepare production deployment checklist",
        "Schedule production deployment",
        "Notify all stakeholders"
    ]
}
```

### **Test 8.4: Generate UAT Report**
```http
GET http://localhost:8080/api/v1/uat/sessions/{session-id}/report
Authorization: Bearer YOUR_TOKEN_HERE
```

**Expected Response:**
```json
{
  "success": true,
  "message": "UAT session report generated successfully",
  "data": {
    "session_id": "uat-session-id",
    "session_name": "RFC-2025-001 UAT Session",
    "rfc_title": "Test RFC - System Enhancement",
    "status": "COMPLETED",
    "scheduled_date": "2025-10-25T10:00:00Z",
    "actual_duration": 4,
    "participants_count": 2,
    "test_cases_summary": {
      "total": 5,
      "passed": 4,
      "failed": 1,
      "not_executed": 0
    },
    "overall_result": "PASSED",
    "pass_rate": 80,
    "summary": "All critical test cases passed. One minor issue found but not blocking.",
    "recommendations": "System approved for production deployment with minor fix.",
    "generated_at": "2025-10-25T14:30:00Z"
  }
}
```

---

## 🔧 **Admin Endpoints (Bonus Testing)**

### **Test Admin.1: Get All Users**
```http
GET http://localhost:8080/api/v1/admin/users
Authorization: Bearer YOUR_ADMIN_TOKEN_HERE
```

### **Test Admin.2: Create New User**
```http
POST http://localhost:8080/api/v1/admin/users
Authorization: Bearer YOUR_ADMIN_TOKEN_HERE
Content-Type: application/json

{
    "username": "john.doe",
    "email": "john.doe@kemenpan.go.id",
    "password": "password123",
    "full_name": "John Doe",
    "phone": "081234567899",
    "department_id": "department-id-uuid",
    "employee_id": "EMP006"
}
```

### **Test Admin.3: Assign Role to User**
```http
POST http://localhost:8080/api/v1/admin/users/{user-id}/roles
Authorization: Bearer YOUR_ADMIN_TOKEN_HERE
Content-Type: application/json

{
    "role_id": "role-id-uuid"
}
```

---

## 📊 **Testing Scenarios & Workflows**

### **Scenario 1: Complete RFC Workflow**
1. **Login** as `admin`
2. **Create RFC** (status: DRAFT)
3. **Add comments** to RFC
4. **Submit RFC** (status: SUBMITTED)
5. **Review RFC** (status: UNDER_REVIEW)
6. **Approve RFC** (status: APPROVED)
7. **Create tasks** for implementation
8. **Schedule UAT session**
9. **Execute UAT** with test cases
10. **Complete UAT** and generate report
11. **Mark RFC as IMPLEMENTED**

### **Scenario 2: Task Management Workflow**
1. **Login** as project manager
2. **Create task** with assignments
3. **Update task progress** periodically
4. **Add dependencies** between tasks
5. **Track time** and completion
6. **Complete task** and mark done

### **Scenario 3: UAT Session Workflow**
1. **Create UAT session** for approved RFC
2. **Add participants** with roles
3. **Create test cases** with steps
4. **Execute test cases** with results
5. **Upload evidence** (screenshots, documents)
6. **Complete session** with summary
7. **Generate UAT report**

---

## 🛠️ **Postman Collection Setup**

### **Environment Variables:**
```javascript
// In Postman Environment
{
  "base_url": "http://localhost:8080",
  "auth_token": "", // Will be set after login
  "user_id": "", // Will be set after login
  "rfc_id": "", // Will be set after creating RFC
  "task_id": "", // Will be set after creating task
  "uat_session_id": "" // Will be set after creating UAT session
}
```

### **Pre-request Script for Authentication:**
```javascript
// Add this to Collection Pre-request Script
if (pm.environment.get("auth_token") && pm.request.url.path.join("/") !== "api/v1/public/auth/login") {
    pm.request.headers.add({
        key: "Authorization",
        value: "Bearer " + pm.environment.get("auth_token")
    });
}
```

### **Test Script for Login:**
```javascript
// Add this to Login request Test tab
if (pm.response.code === 200) {
    const responseJson = pm.response.json();
    pm.environment.set("auth_token", responseJson.data.token);
    pm.environment.set("user_id", responseJson.data.user.id);
    pm.test("Login successful", function () {
        pm.response.to.have.status(200);
        pm.expect(responseJson.success).to.be.true;
    });
}
```

---

## ✅ **Ready for Testing!**

**Semua API endpoints untuk komponen 1-8 sudah siap untuk testing!** 

**Untuk memulai testing:**
1. ✅ Start server: `go run main.go` atau `.\main.exe`
2. ✅ Import collection ke Postman
3. ✅ Set environment variables 
4. ✅ Login untuk mendapatkan token
5. ✅ Test semua endpoints sesuai workflow

**Total API Endpoints Ready:** **46 endpoints**
**Components Ready:** **8/13 (62% complete)**
**Production Ready:** **✅ YES untuk core functionality**
