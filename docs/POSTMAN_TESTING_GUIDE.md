# 🚀 Quick Testing Guide - Management Proyek BKN API

## 📥 Import ke Postman

### 1. Import Collection
1. Buka Postman
2. Klik **Import** 
3. Pilih file: `Management_Proyek_BKN_API_Collection.postman_collection.json`
4. Klik **Import**

### 2. Import Environment
1. Klik **Import** lagi
2. Pilih file: `Management_Proyek_BKN_Environment.postman_environment.json`
3. Klik **Import**
4. Pilih environment **"Management Proyek BKN - Environment"** di pojok kanan atas

## 🔧 Setup Database

### 1. Pastikan PostgreSQL Running
```bash
# Check PostgreSQL service
net start postgresql

# Connect to database
psql -U postgres -d psidpm
```

### 2. Run Migration (Optional - jika belum)
```sql
-- Run these in psql
\i migrations/007_add_reporting_tables.sql
\i migrations/008_add_workflow_system.sql
\i migrations/009_add_digital_signature_system.sql
```

### 3. Start Application
```bash
cd "c:\GO\Management Proyek Bkn"
go run main.go
```

Server akan running di: `http://localhost:8080`

## 🧪 Testing Sequence (Recommended Order)

### Step 1: 🔐 Authentication
**Folder: 🔐 Authentication → Login**

```json
POST /api/v1/public/auth/login
{
  "username": "admin", 
  "password": "password123"
}
```

✅ **Expected Result:**
- Status: 200 OK
- Token akan otomatis tersimpan di environment variable `auth_token`
- Semua request selanjutnya akan menggunakan token ini

### Step 2: 🔔 Test Real-time Dashboard
**Folder: 🔔 Real-time Dashboard & Notifications → Dashboard**

1. **Get Dashboard Stats**
   ```
   GET /api/v1/dashboard/stats
   ```

2. **Get Recent RFCs**
   ```
   GET /api/v1/dashboard/recent-rfcs
   ```

3. **Create Notification**
   ```json
   POST /api/v1/notifications
   {
     "title": "Test Notification",
     "message": "Testing notification system",
     "type": "SYSTEM_TEST"
   }
   ```

### Step 3: 📊 Test Automated Reporting
**Folder: 📊 Automated Reporting → Reports**

1. **Create Report Template**
   ```json
   POST /api/v1/reports/templates
   {
     "name": "Test Report Template",
     "type": "RFC_SUMMARY",
     "description": "Test template"
   }
   ```

2. **Create Report**
   ```json
   POST /api/v1/reports
   {
     "name": "Test Monthly Report",
     "type": "RFC_SUMMARY",
     "format": "PDF"
   }
   ```

3. **List Reports**
   ```
   GET /api/v1/reports
   ```

### Step 4: 🔄 Test RFC Workflow
**Folder: 🔄 RFC Workflow Refinement → Workflow Definitions**

1. **Create Workflow Definition**
   ```json
   POST /api/v1/workflows/definitions
   {
     "name": "Test RFC Workflow",
     "description": "Test workflow for RFC",
     "entity_type": "RFC",
     "steps": [
       {
         "step_id": "review",
         "name": "Review Step",
         "type": "APPROVAL",
         "required_approvals": 1
       }
     ]
   }
   ```

2. **List Workflow Definitions**
   ```
   GET /api/v1/workflows/definitions
   ```

3. **Start Workflow Instance**
   ```json
   POST /api/v1/workflows/instances
   {
     "definition_id": "uuid-dari-step-1",
     "entity_type": "RFC",
     "context": {"test": true}
   }
   ```

### Step 5: 🔐 Test Digital Signature
**Folder: 🔐 TTE Digital Signature → Certificates**

1. **Create Certificate**
   ```json
   POST /api/v1/digital-signature/certificates
   {
     "certificate_type": "PERSONAL",
     "tte_provider_id": "BSRE",
     "subject": {
       "common_name": "Test User",
       "organization": "BKN"
     },
     "validity_years": 1
   }
   ```

2. **List Certificates**
   ```
   GET /api/v1/digital-signature/certificates
   ```

3. **Upload Document** (Documents folder)
   ```
   POST /api/v1/digital-signature/documents
   - Upload file PDF/DOC
   - Set entity_type: RFC
   - Set title: Test Document
   ```

4. **Sign Document**
   ```json
   POST /api/v1/digital-signature/documents/{document_id}/sign
   {
     "certificate_id": "uuid-dari-step-1",
     "signature_type": "APPROVAL"
   }
   ```

## 📋 Response Validation Checklist

### ✅ Success Indicators:
- **Status Code**: 200, 201 (success)
- **Response Format**:
  ```json
  {
    "success": true,
    "data": { ... }
  }
  ```

### ❌ Error Indicators:
- **Status Code**: 400, 401, 404, 500
- **Response Format**:
  ```json
  {
    "success": false,
    "message": "Error description"
  }
  ```

## 🔍 Common Testing Scenarios

### Scenario 1: Complete Workflow Test
1. Login → Get token
2. Create workflow definition
3. Start workflow instance
4. Process approval
5. Check workflow status

### Scenario 2: Document Signing Flow
1. Login → Get token
2. Create certificate
3. Upload document
4. Create signing request
5. Sign document
6. Verify signature

### Scenario 3: Reporting Automation
1. Login → Get token
2. Create report template
3. Create scheduled report
4. Generate report
5. Download report

## 🐛 Troubleshooting

### Problem: 401 Unauthorized
**Solution**: 
- Check if you ran the Login request first
- Verify token is saved in environment variables
- Check token format in Authorization header

### Problem: 500 Internal Server Error
**Solution**:
- Check if Go application is running (`go run main.go`)
- Verify database connection
- Check application logs

### Problem: 404 Not Found
**Solution**:
- Verify endpoint URL is correct
- Check if route is properly configured
- Confirm server is running on correct port (8080)

### Problem: Database Connection Error
**Solution**:
```bash
# Check PostgreSQL status
net start postgresql

# Verify database exists
psql -U postgres -l | grep psidpm

# Create database if needed
createdb -U postgres psidpm
```

## 📊 Expected Test Results

### ✅ All Systems Working:
- **Authentication**: Token received and saved
- **Dashboard**: Statistics data returned
- **Notifications**: Created successfully
- **Reports**: Templates and reports created
- **Workflows**: Definitions and instances created
- **Digital Signature**: Certificates and documents handled

### 📈 Performance Benchmarks:
- **Response Time**: < 500ms for most endpoints
- **File Upload**: < 5s for documents up to 50MB
- **Database Queries**: < 100ms for simple queries

## 🎯 Next Steps After Testing

1. **Production Setup**: Configure production database
2. **SSL Setup**: Enable HTTPS for production
3. **Authentication**: Integrate with actual user system
4. **TTE Integration**: Configure real TTE providers
5. **Email Setup**: Configure SMTP for notifications

---

**Happy Testing! 🚀**

Jika ada error atau pertanyaan, check aplikasi logs atau tanyakan untuk troubleshooting lebih lanjut.