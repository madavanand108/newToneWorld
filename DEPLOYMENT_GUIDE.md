# 🚀 Activity Tracker - Deployment & Hosting Guide

**Last Updated:** March 13, 2026

---

## 📋 Deployment Options

### Option 1: Docker Compose (Local/Development)

Easiest for local testing with full stack.

```bash
# Copy environment file
cp backend/.env.example backend/.env

# Edit .env with your settings
# nano backend/.env

# Start all services
docker-compose up -d

# Access
# Frontend: http://localhost:3000
# Backend: http://localhost:8080
# Database: localhost:5432

# Stop services
docker-compose down
```

---

## 🌥️ Cloud Hosting Options

### Option A: Heroku (Simplest)

**Pros:** Easy deployment, free tier, managed databases  
**Cons:** Limited free tier, slower cold starts

**Setup:**

```bash
# 1. Install Heroku CLI
# https://devcenter.heroku.com/articles/heroku-cli

# 2. Login
heroku login

# 3. Create app
heroku create activity-tracker-api
heroku create activity-tracker-frontend

# 4. Add PostgreSQL addon
heroku addons:create heroku-postgresql:hobby-dev -a activity-tracker-api

# 5. Set environment variables
heroku config:set JWT_SECRET=your-secret-key -a activity-tracker-api
heroku config:set CORS_ORIGIN=https://activity-tracker-frontend.herokuapp.com

# 6. Deploy backend
git push heroku master

# 7. Run migrations
heroku run "psql < migrations/001_initial_schema.sql" -a activity-tracker-api

# 8. Deploy frontend (requires to point to backend)
# Set REACT_APP_API_URL to your Heroku backend URL
heroku config:set REACT_APP_API_URL=https://activity-tracker-api.herokuapp.com/api

# 9. View logs
heroku logs --tail
```

---

### Option B: AWS EC2 + RDS

**Pros:** Full control, scalable, cost-effective  
**Cons:** More setup, need AWS knowledge

**Architecture:**
```
┌─────────────────┐
│   Route 53      │  (DNS)
└────────┬────────┘
         │
   ┌─────▼──────┐
   │  CloudFront│  (CDN - Frontend)
   └─────┬──────┘
         │
   ┌─────▼────────────┐
   │  S3 / Nginx      │  (Frontend hosting)
   └──────────────────┘

┌─────────────────┐
│  ALB/ELB        │  (Load Balancer)
└────────┬────────┘
         │
   ┌─────▼──────────┐
   │ EC2 Instances  │  (Backend)
   │ (ASG)          │
   └────────┬───────┘
            │
    ┌───────▼────────┐
    │  RDS Database  │
    │  (PostgreSQL)  │
    └────────────────┘
```

**Setup Steps:**

1. **Create EC2 Instance**
```bash
# Ubuntu 20.04 LTS, t3.medium or larger
# Security group: Allow 22 (SSH), 8080 (backend), 80/443 (frontend)
```

2. **Connect and Setup**
```bash
# SSH into instance
ssh -i your-key.pem ubuntu@your-ec2-ip

# Update system
sudo apt update && sudo apt upgrade -y

# Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# Install Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# Clone repository
git clone https://github.com/your-username/activity-tracker.git
cd activity-tracker

# Create .env file
cp backend/.env.example backend/.env
nano backend/.env  # Edit with your values
```

3. **Create RDS Database**
```bash
# Using AWS Console or CLI
aws rds create-db-instance \
  --db-instance-identifier activity-tracker-db \
  --db-instance-class db.t3.micro \
  --engine postgres \
  --master-username postgres \
  --master-user-password your-strong-password \
  --allocated-storage 20
```

4. **Deploy with Docker Compose**
```bash
# Update docker-compose.yml to point to RDS
nano docker-compose.yml

# Start services
docker-compose up -d

# View logs
docker-compose logs -f backend
```

---

### Option C: DigitalOcean (Balanced Cost/Features)

**Pros:** Affordable, good documentation, App Platform  
**Cons:** Less ecosystem than AWS

**Setup with App Platform:**

1. **Push to GitHub**
```bash
git push origin master
```

2. **Create App on DigitalOcean**
- Go to DigitalOcean > Apps
- Connect GitHub repository
- Set up services:
  - Backend (source: `backend/`, port 8080)
  - Frontend (source: `frontend/`, port 3000)
  - Database (PostgreSQL)

3. **Configure Environment**
- Add environment variables in App Platform UI
- Set CORS_ORIGIN, JWT_SECRET, API_URL, etc.

4. **Deploy**
- Click "Deploy" button
- Uses CI/CD automatically

**Cost:** ~$5-15/month for small app

---

### Option D: Vercel + Render (Frontend + Backend Separation)

**Best for:** Optimal performance, modern cloud-native

**Frontend on Vercel:**
```bash
# 1. Connect GitHub to Vercel
# vercel.com

# 2. Import project
# Select activity-tracker > frontend

# 3. Set environment variables
# REACT_APP_API_URL=https://api.yourdomain.com/api

# 4. Deploy
# Automatic on push to master
```

**Backend on Render:**
```bash
# 1. Go to render.com

# 2. Create Web Service
# Connect GitHub > activity-tracker
# Build command: cd backend && go build
# Start command: ./activity-tracker

# 3. Add PostgreSQL service
# Render > New > PostgreSQL

# 4. Connect services
# Set DB_HOST, DB_USER, DB_PASSWORD from Postgres service

# 5. Deploy
# Automatic on push
```

**Cost:** Frontend free tier, Backend ~$7+/month

---

### Option E: Kubernetes (K8s) - Production Enterprise

**Pros:** Scalable, auto-healing, production-ready  
**Cons:** Complex, needs DevOps knowledge

**Services:**
- AWS EKS
- Google GKE
- Azure AKS
- DigitalOcean Kubernetes

**Sample Kubernetes Manifests:**

```yaml
# backend-deployment.yml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: activity-tracker-backend
spec:
  replicas: 3
  selector:
    matchLabels:
      app: activity-tracker-backend
  template:
    metadata:
      labels:
        app: activity-tracker-backend
    spec:
      containers:
      - name: backend
        image: ghcr.io/your-username/activity-tracker-backend:latest
        ports:
        - containerPort: 8080
        env:
        - name: DB_HOST
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: host
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: password
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
```

---

## 📝 Environment Variables Required

### Backend

```env
DB_HOST=your-db-host
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your-strong-password
DB_NAME=activity_tracker
JWT_SECRET=your-long-secure-random-string
SERVER_PORT=8080
CORS_ORIGIN=https://your-frontend-domain.com
```

### Frontend

```env
REACT_APP_API_URL=https://your-backend-domain.com/api
REACT_APP_SYNC_INTERVAL=30000
```

---

## 🔒 Security Checklist

- [ ] Use HTTPS everywhere
- [ ] Enable CORS only for frontend domain
- [ ] Use strong JWT_SECRET (min 32 characters)
- [ ] Enable database encryption
- [ ] Use environment variables (never hardcode secrets)
- [ ] Enable SSL/TLS for database
- [ ] Setup firewall rules
- [ ] Enable logging and monitoring
- [ ] Regular backups
- [ ] Update dependencies regularly
- [ ] Use secrets manager (AWS Secrets, HashiCorp Vault)

---

## 📊 Monitoring & Logging

### Backend Monitoring
- **ErrorTracking:** Sentry
- **Monitoring:** New Relic, DataDog
- **Logging:** ELK Stack, Cloudwatch
- **Uptime:** StatusPage.io

### Frontend Monitoring
- **Error:** Sentry, LogRocket
- **Analytics:** Google Analytics, Mixpanel
- **Performance:** New Relic, Datadog

---

## 🔄 CI/CD Pipeline

Already configured in `.github/workflows/`:

**Triggers:**
- Push to master/main/develop
- Pull requests

**Steps:**
1. Run tests
2. Run linting
3. Build Docker images
4. Push to registry
5. Deploy to production (on master only)

---

## 💰 Cost Estimates

| Option | Tier | Frontend | Backend | Database | Total/Mo |
|--------|------|----------|---------|----------|----------|
| Heroku | Prod | $7 | $7 | $9 | $23 |
| AWS | Small | $5* | $15 | $20 | $40 |
| DigitalOcean | App | Free** | $12 | $15 | $27 |
| Vercel + Render | Prod | Free | $7 | $7 | $14 |

*S3 + CloudFront
**Limited free tier

---

## 🚀 Recommended Setup

### Development
```bash
docker-compose up
```

### Staging
- Use DigitalOcean App Platform for ease
- Cost: ~$30/month
- Auto-deploys on push to develop branch

### Production
- Use Vercel (Frontend) + Render (Backend)
- Cost: ~$15/month minimum
- Best performance-to-cost ratio
- OR use AWS for more control

---

## 📚 Deployment Checklist

Before deploying to production:

- [ ] All tests passing
- [ ] Linting passing
- [ ] Environment variables set
- [ ] Database backups enabled
- [ ] SSL/HTTPS configured
- [ ] CORS settings correct
- [ ] Rate limiting enabled
- [ ] Logging enabled
- [ ] Monitoring setup
- [ ] Rollback plan ready
- [ ] Documentation updated

---

## 🔗 Useful Resources

- [Docker Documentation](https://docs.docker.com/)
- [GitHub Actions](https://github.com/features/actions)
- [Heroku Deployment](https://devcenter.heroku.com/)
- [AWS EC2](https://aws.amazon.com/ec2/)
- [DigitalOcean](https://www.digitalocean.com/)
- [Vercel](https://vercel.com/)
- [Render](https://render.com/)

---

**Ready to deploy!** Choose an option above based on your needs and budget.
