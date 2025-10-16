# RFC Workflow Refinement System - Complete Documentation

## Overview

The RFC Workflow Refinement system is an advanced, configurable workflow engine designed to automate and manage approval processes for RFC (Request for Change) and other business processes within the Management Proyek BKN system.

## System Architecture

### Core Components

1. **Workflow Engine** (`internal/workflow/engine.go`)
   - Manages workflow execution and state transitions
   - Handles approval processing and routing
   - Monitors SLA compliance and escalations
   - Executes automated actions

2. **Approval Matrix Service** (`internal/workflow/approval_matrix.go`)
   - Dynamic approval routing based on configurable conditions
   - Automatic workflow generation from approval requirements
   - Multi-level approval support with parallel/sequential processing

3. **Workflow Models** (`internal/workflow/models.go`)
   - Comprehensive data structures for workflow management
   - Support for complex approval scenarios
   - Built-in validation and business logic

4. **Database Schema** (`migrations/008_add_workflow_system.sql`)
   - 5 core tables with optimized indexing
   - JSONB support for flexible configurations
   - Audit trails and history tracking

## Database Schema

### Core Tables

```sql
-- Workflow Definitions: Reusable workflow templates
CREATE TABLE workflow_definitions (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(100),
    steps JSONB NOT NULL,
    is_active BOOLEAN DEFAULT true,
    default_sla_hours INTEGER,
    metadata JSONB,
    permissions JSONB,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Workflow Instances: Active workflow executions
CREATE TABLE workflow_instances (
    id UUID PRIMARY KEY,
    definition_id UUID REFERENCES workflow_definitions(id),
    entity_id UUID NOT NULL,
    entity_type VARCHAR(100) NOT NULL,
    current_step VARCHAR(255),
    status VARCHAR(50) DEFAULT 'PENDING',
    context JSONB,
    step_states JSONB,
    started_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP,
    sla_breached BOOLEAN DEFAULT false,
    sla_breached_at TIMESTAMP,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Workflow History: Complete audit trail
CREATE TABLE workflow_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    instance_id UUID REFERENCES workflow_instances(id),
    step_id VARCHAR(255),
    action VARCHAR(100),
    user_id UUID REFERENCES users(id),
    user_name VARCHAR(255),
    comments TEXT,
    from_status VARCHAR(50),
    to_status VARCHAR(50),
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Approval Matrices: Dynamic approval routing
CREATE TABLE approval_matrices (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    entity_type VARCHAR(100) NOT NULL,
    priority INTEGER DEFAULT 1,
    conditions JSONB NOT NULL,
    levels JSONB NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Workflow Permissions: Access control
CREATE TABLE workflow_permissions (
    id UUID PRIMARY KEY,
    instance_id UUID REFERENCES workflow_instances(id),
    user_id UUID REFERENCES users(id),
    permission VARCHAR(50) NOT NULL,
    granted_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW()
);
```

## API Endpoints

### Workflow Definitions

#### Create Workflow Definition
```http
POST /api/v1/workflows/definitions
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "RFC Approval Workflow",
  "description": "Standard RFC approval process",
  "category": "RFC",
  "steps": [
    {
      "id": "initial_review",
      "name": "Initial Review",
      "type": "APPROVAL",
      "required_roles": ["reviewer"],
      "approval_count": 1,
      "is_parallel": false,
      "auto_advance": false,
      "next_steps": ["technical_review"],
      "sla_hours": 24
    },
    {
      "id": "technical_review",
      "name": "Technical Review",
      "type": "APPROVAL",
      "required_roles": ["technical_lead"],
      "approval_count": 1,
      "is_parallel": false,
      "auto_advance": false,
      "next_steps": ["final_approval"],
      "sla_hours": 48
    },
    {
      "id": "final_approval",
      "name": "Final Approval",
      "type": "APPROVAL",
      "required_roles": ["manager"],
      "approval_count": 1,
      "is_parallel": false,
      "auto_advance": false,
      "next_steps": [],
      "sla_hours": 24
    }
  ],
  "is_active": true,
  "default_sla_hours": 72,
  "metadata": {
    "category": "standard",
    "auto_notification": true
  }
}
```

#### List Workflow Definitions
```http
GET /api/v1/workflows/definitions?active_only=true&limit=10&offset=0
Authorization: Bearer <token>
```

#### Get Workflow Definition
```http
GET /api/v1/workflows/definitions/{id}
Authorization: Bearer <token>
```

#### Update Workflow Definition
```http
PUT /api/v1/workflows/definitions/{id}
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Updated RFC Workflow",
  "is_active": false
}
```

### Workflow Instances

#### Start Workflow
```http
POST /api/v1/workflows/instances
Authorization: Bearer <token>
Content-Type: application/json

{
  "definition_id": "550e8400-e29b-41d4-a716-446655440000",
  "entity_id": "550e8400-e29b-41d4-a716-446655440001",
  "entity_type": "RFC",
  "context": {
    "rfc_number": "RFC-2024-001",
    "priority": "HIGH",
    "impact_level": "MEDIUM",
    "cost_estimate": 50000,
    "department": "IT"
  }
}
```

#### Start Workflow from Matrix
```http
POST /api/v1/workflows/instances/from-matrix
Authorization: Bearer <token>
Content-Type: application/json

{
  "entity_id": "550e8400-e29b-41d4-a716-446655440001",
  "entity_type": "RFC",
  "context": {
    "impact_level": "HIGH",
    "cost_estimate": 100000,
    "department": "Finance"
  }
}
```

#### Process Approval
```http
POST /api/v1/workflows/instances/{id}/approve
Authorization: Bearer <token>
Content-Type: application/json

{
  "action": "APPROVE",
  "comments": "Approved with minor modifications required",
  "metadata": {
    "conditions": ["Implement additional security measures"],
    "next_review_date": "2024-11-01"
  }
}
```

#### Get Workflow History
```http
GET /api/v1/workflows/instances/{id}/history
Authorization: Bearer <token>
```

### Approval Matrices

#### Create Approval Matrix
```http
POST /api/v1/workflows/matrices
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "High Impact RFC Matrix",
  "description": "Approval matrix for high-impact RFCs",
  "entity_type": "RFC",
  "conditions": [
    {
      "field": "impact_level",
      "operator": "eq",
      "value": "HIGH"
    },
    {
      "field": "cost_estimate",
      "operator": "gte",
      "value": 75000
    }
  ],
  "levels": [
    {
      "level": 1,
      "name": "Department Review",
      "required_count": 1,
      "is_parallel": false,
      "approvers": [
        {
          "type": "ROLE",
          "role_id": "dept_manager_role_id",
          "min_count": 1,
          "is_required": true,
          "order": 1
        }
      ],
      "sla_hours": 24
    },
    {
      "level": 2,
      "name": "Executive Approval",
      "required_count": 2,
      "is_parallel": true,
      "approvers": [
        {
          "type": "ROLE",
          "role_id": "cio_role_id",
          "min_count": 1,
          "is_required": true,
          "order": 1
        },
        {
          "type": "ROLE",
          "role_id": "cfo_role_id",
          "min_count": 1,
          "is_required": true,
          "order": 1
        }
      ],
      "sla_hours": 48
    }
  ],
  "is_active": true,
  "priority": 10
}
```

#### Test Approval Matrix
```http
POST /api/v1/workflows/matrices/test
Authorization: Bearer <token>
Content-Type: application/json

{
  "context": {
    "impact_level": "HIGH",
    "cost_estimate": 100000,
    "department": "IT"
  }
}
```

### User-Specific Endpoints

#### Get Pending Approvals
```http
GET /api/v1/workflows/user/pending-approvals?limit=20&offset=0
Authorization: Bearer <token>
```

Response:
```json
{
  "data": [
    {
      "instance_id": "550e8400-e29b-41d4-a716-446655440002",
      "workflow_name": "RFC Approval Workflow",
      "entity_type": "RFC",
      "entity_id": "550e8400-e29b-41d4-a716-446655440001",
      "current_step": "technical_review",
      "step_type": "APPROVAL",
      "priority": "HIGH",
      "status": "ACTIVE",
      "created_at": "2024-10-07T10:00:00Z",
      "sla_due_date": "2024-10-09T10:00:00Z",
      "sla_status": "ON_TIME",
      "requester_info": {
        "id": "550e8400-e29b-41d4-a716-446655440003",
        "name": "John Doe",
        "email": "john.doe@example.com"
      },
      "context": {
        "rfc_number": "RFC-2024-001",
        "priority": "HIGH"
      },
      "can_approve": true,
      "can_delegate": true
    }
  ],
  "pagination": {
    "total": 5,
    "limit": 20,
    "offset": 0,
    "pages": 1
  }
}
```

## Integration Examples

### RFC System Integration

The workflow system integrates seamlessly with the existing RFC management system:

#### Automatic Workflow Trigger
```javascript
// In RFC creation/update handler
const rfcData = {
  id: rfc.id,
  impact_level: rfc.impact_level,
  cost_estimate: rfc.cost_estimate,
  department: rfc.department,
  priority: rfc.priority
};

// Trigger workflow based on approval matrix
const response = await fetch('/api/v1/workflows/instances/from-matrix', {
  method: 'POST',
  headers: {
    'Authorization': `Bearer ${token}`,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    entity_id: rfc.id,
    entity_type: 'RFC',
    context: rfcData
  })
});
```

#### Check Workflow Status
```javascript
const workflowStatus = await fetch(`/api/v1/rfc/${rfcId}/workflow/status`, {
  headers: { 'Authorization': `Bearer ${token}` }
});
```

### Email Notifications

The system automatically sends email notifications for:

- Workflow started
- Approval requests
- SLA breach warnings
- Workflow completed/rejected
- Escalations

### Webhook Support

External systems can receive workflow events:

```http
POST /api/v1/webhooks/workflow/notification
Content-Type: application/json

{
  "event_type": "workflow.started",
  "instance_id": "550e8400-e29b-41d4-a716-446655440002",
  "entity_type": "RFC",
  "entity_id": "550e8400-e29b-41d4-a716-446655440001",
  "workflow_name": "RFC Approval Workflow",
  "timestamp": "2024-10-07T10:00:00Z"
}
```

## Advanced Features

### Conditional Routing

Workflows support conditional routing based on context:

```json
{
  "step": {
    "id": "risk_assessment",
    "conditions": [
      {
        "expression": "context.risk_level == 'HIGH'",
        "next_step": "security_review"
      },
      {
        "expression": "context.risk_level == 'LOW'",
        "next_step": "final_approval"
      }
    ]
  }
}
```

### SLA Management

Automated SLA monitoring with escalation:

```json
{
  "sla": {
    "total_hours": 72,
    "business_hours_only": true,
    "notifications": [
      {
        "percent_threshold": 75,
        "recipients": ["manager@example.com"],
        "template": "sla_warning"
      }
    ],
    "escalation_path": [
      {
        "level": 1,
        "hours": 24,
        "recipients": ["supervisor_id"],
        "actions": [
          {
            "type": "SEND_EMAIL",
            "parameters": {
              "template": "escalation_level_1"
            }
          }
        ]
      }
    ]
  }
}
```

### Parallel Approvals

Support for parallel approval processing:

```json
{
  "step": {
    "id": "parallel_review",
    "type": "APPROVAL",
    "is_parallel": true,
    "approval_count": 2,
    "required_roles": ["tech_lead", "security_lead"],
    "required_users": ["user1_id", "user2_id"]
  }
}
```

## Monitoring and Analytics

### Admin Metrics
```http
GET /api/v1/workflows/admin/metrics
Authorization: Bearer <admin_token>
```

Response includes:
- Total workflows by status
- Average processing time
- SLA compliance rates
- Bottleneck analysis
- Performance trends

### Performance Monitoring

The system tracks:
- Workflow completion times
- Approval response times
- SLA breach rates
- User performance metrics
- System resource usage

## Security Considerations

### Access Control

- Role-based permissions for workflow operations
- Fine-grained access control per workflow step
- Audit trails for all workflow actions
- Secure API endpoints with JWT authentication

### Data Protection

- Encrypted sensitive data in workflow context
- GDPR-compliant data retention policies
- Secure webhook endpoints
- Input validation and sanitization

## Best Practices

### Workflow Design

1. **Keep Steps Simple**: Each step should have a single, clear purpose
2. **Use Descriptive Names**: Step and workflow names should be self-explanatory
3. **Set Realistic SLAs**: Consider business processes and user availability
4. **Plan for Exceptions**: Include error handling and escalation paths

### Approval Matrix Configuration

1. **Prioritize Matrices**: Use priority field to handle overlapping conditions
2. **Test Thoroughly**: Use the test endpoint to validate matrix logic
3. **Document Conditions**: Clearly document approval criteria
4. **Regular Review**: Periodically review and update approval matrices

### Performance Optimization

1. **Use Indexes**: Leverage database indexes for frequent queries
2. **Batch Operations**: Use bulk operations for multiple approvals
3. **Cache Results**: Cache frequently accessed workflow definitions
4. **Monitor Resources**: Regular monitoring of database and API performance

## Troubleshooting

### Common Issues

1. **Workflow Stuck**: Check user permissions and SLA deadlines
2. **Matrix Not Matching**: Verify condition logic and field names
3. **Email Not Sending**: Check email service configuration
4. **Performance Issues**: Review database indexes and query patterns

### Debug Endpoints

```http
GET /api/v1/workflows/instances/{id}/debug
GET /api/v1/workflows/matrices/{id}/debug
```

## Migration and Deployment

### Database Migration
```bash
# Run the workflow system migration
psql -h localhost -U postgres -d psidpm -f migrations/008_add_workflow_system.sql
```

### Configuration

Environment variables:
```env
WORKFLOW_SLA_CHECK_INTERVAL=300  # 5 minutes
WORKFLOW_EMAIL_ENABLED=true
WORKFLOW_WEBHOOK_TIMEOUT=30
WORKFLOW_MAX_PARALLEL_APPROVALS=10
```

## Future Enhancements

1. **Workflow Templates**: Pre-built workflow templates for common processes
2. **AI-Powered Routing**: Machine learning-based approval routing
3. **Mobile Integration**: Mobile app for approval processing
4. **Advanced Analytics**: Predictive analytics for workflow optimization
5. **Integration Marketplace**: Third-party integrations and plugins

---

This comprehensive workflow system provides a robust foundation for managing complex approval processes while maintaining flexibility and scalability for future requirements.