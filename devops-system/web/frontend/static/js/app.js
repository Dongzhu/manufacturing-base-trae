/**
 * DevOps智能运维平台 - 前端主应用
 * 单页面应用架构，包含认证、API封装、路由、各功能页面
 */
(function () {
    'use strict';

    // ==================== 配置 ====================
    const CONFIG = {
        API_BASE: '/api',
        TOKEN_KEY: 'devops_token',
        USER_KEY: 'devops_user',
        REFRESH_INTERVAL: 30000,
        PAGES: ['dashboard', 'services', 'deploy', 'monitor', 'logs', 'backup', 'terminal', 'settings']
    };

    // ==================== 状态管理 ====================
    const state = {
        token: localStorage.getItem(CONFIG.TOKEN_KEY),
        user: JSON.parse(localStorage.getItem(CONFIG.USER_KEY) || 'null'),
        currentPage: 'dashboard',
        refreshTimer: null,
        monitorTimer: null,
        logWs: null,
        terminalHistory: [],
        historyIndex: -1,
        metricsHistory: {
            cpu: [],
            memory: [],
            disk: [],
            network: []
        }
    };

    // ==================== 工具函数 ====================
    const utils = {
        formatTime(date) {
            const d = date || new Date();
            const pad = (n) => n.toString().padStart(2, '0');
            return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
        },

        formatTimeShort(date) {
            const d = date || new Date();
            const pad = (n) => n.toString().padStart(2, '0');
            return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
        },

        formatBytes(bytes) {
            if (bytes === 0) return '0 B';
            const k = 1024;
            const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
            const i = Math.floor(Math.log(bytes) / Math.log(k));
            return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
        },

        formatUptime(seconds) {
            const d = Math.floor(seconds / 86400);
            const h = Math.floor((seconds % 86400) / 3600);
            const m = Math.floor((seconds % 3600) / 60);
            if (d > 0) return `${d}天${h}小时`;
            if (h > 0) return `${h}小时${m}分钟`;
            return `${m}分钟`;
        },

        escapeHtml(text) {
            const div = document.createElement('div');
            div.textContent = text;
            return div.innerHTML;
        },

        generateId() {
            return Math.random().toString(36).substr(2, 9);
        },

        debounce(fn, delay) {
            let timer = null;
            return function (...args) {
                if (timer) clearTimeout(timer);
                timer = setTimeout(() => fn.apply(this, args), delay);
            };
        }
    };

    // ==================== Mock数据 ====================
    const mockData = {
        services: [
            { id: 1, name: 'api-gateway', status: 'running', port: 8080, cpu: 12.5, memory: 256, uptime: 86400 * 3, desc: 'API网关服务' },
            { id: 2, name: 'auth-service', status: 'running', port: 8081, cpu: 8.3, memory: 192, uptime: 86400 * 2, desc: '认证授权服务' },
            { id: 3, name: 'manufacturing-service', status: 'running', port: 8082, cpu: 25.7, memory: 512, uptime: 86400 * 5, desc: '制造业务服务' },
            { id: 4, name: 'database', status: 'running', port: 5432, cpu: 5.2, memory: 1024, uptime: 86400 * 7, desc: 'PostgreSQL数据库' },
            { id: 5, name: 'redis', status: 'running', port: 6379, cpu: 2.1, memory: 128, uptime: 86400 * 7, desc: 'Redis缓存服务' },
            { id: 6, name: 'message-queue', status: 'stopped', port: 5672, cpu: 0, memory: 0, uptime: 0, desc: '消息队列服务' },
            { id: 7, name: 'monitoring-agent', status: 'running', port: 9090, cpu: 3.8, memory: 64, uptime: 86400 * 1, desc: '监控采集代理' },
            { id: 8, name: 'nginx', status: 'running', port: 80, cpu: 1.5, memory: 48, uptime: 86400 * 7, desc: 'Nginx反向代理' }
        ],

        deployments: [
            { id: 1, version: 'v2.3.1', env: 'production', status: 'success', time: new Date(Date.now() - 3600000 * 2), operator: 'admin', commit: '修复生产环境内存泄漏问题' },
            { id: 2, version: 'v2.3.0', env: 'production', status: 'success', time: new Date(Date.now() - 3600000 * 24), operator: 'admin', commit: '新增生产计划模块' },
            { id: 3, version: 'v2.2.9', env: 'staging', status: 'failed', time: new Date(Date.now() - 3600000 * 48), operator: 'dev', commit: '测试环境部署失败' },
            { id: 4, version: 'v2.2.8', env: 'production', status: 'success', time: new Date(Date.now() - 3600000 * 72), operator: 'admin', commit: '性能优化' },
            { id: 5, version: 'v2.2.7', env: 'production', status: 'success', time: new Date(Date.now() - 3600000 * 96), operator: 'admin', commit: '安全补丁更新' }
        ],

        alerts: [
            { id: 1, level: 'critical', title: '磁盘空间不足', desc: '根分区使用率已达95%，请及时清理', time: new Date(Date.now() - 600000) },
            { id: 2, level: 'warning', title: 'CPU使用率过高', desc: 'manufacturing-service CPU使用率超过80%', time: new Date(Date.now() - 1800000) },
            { id: 3, level: 'warning', title: '服务异常停止', desc: 'message-queue 服务已停止运行', time: new Date(Date.now() - 3600000) },
            { id: 4, level: 'info', title: '系统备份完成', desc: '每日自动备份任务已成功完成', time: new Date(Date.now() - 7200000) }
        ],

        backups: [
            { id: 1, name: 'backup_20260624_020000', size: 2560, time: new Date(Date.now() - 3600000 * 8), type: 'auto', status: 'success' },
            { id: 2, name: 'backup_20260623_020000', size: 2480, time: new Date(Date.now() - 3600000 * 32), type: 'auto', status: 'success' },
            { id: 3, name: 'backup_v2.3.0_release', size: 2350, time: new Date(Date.now() - 3600000 * 48), type: 'manual', status: 'success' },
            { id: 4, name: 'backup_20260622_020000', size: 2420, time: new Date(Date.now() - 3600000 * 56), type: 'auto', status: 'success' }
        ],

        logs: [
            { time: new Date(), level: 'info', message: '系统启动完成' },
            { time: new Date(Date.now() - 5000), level: 'info', message: '[api-gateway] 服务启动成功，监听端口 8080' },
            { time: new Date(Date.now() - 10000), level: 'info', message: '[auth-service] 数据库连接池初始化完成' },
            { time: new Date(Date.now() - 15000), level: 'warn', message: '[manufacturing-service] 检测到慢查询，执行时间: 2.3s' },
            { time: new Date(Date.now() - 20000), level: 'error', message: '[message-queue] 连接被拒绝，服务可能未启动' },
            { time: new Date(Date.now() - 25000), level: 'debug', message: '[redis] 缓存命中率: 98.5%' },
            { time: new Date(Date.now() - 30000), level: 'info', message: '[nginx] 配置重载完成' }
        ],

        systemInfo: {
            hostname: 'prod-server-01',
            os: 'Ubuntu 22.04 LTS',
            kernel: '5.15.0-91-generic',
            cpuCores: 8,
            totalMemory: 16384,
            totalDisk: 512000,
            uptime: 86400 * 7
        }
    };

    // ==================== API封装 ====================
    const api = {
        async request(endpoint, options = {}) {
            const url = CONFIG.API_BASE + endpoint;
            const headers = {
                'Content-Type': 'application/json',
                ...options.headers
            };

            if (state.token) {
                headers['Authorization'] = `Bearer ${state.token}`;
            }

            const config = {
                ...options,
                headers
            };

            try {
                const response = await fetch(url, config);

                if (response.status === 401) {
                    auth.logout();
                    throw new Error('登录已过期，请重新登录');
                }

                if (!response.ok) {
                    const data = await response.json().catch(() => ({}));
                    throw new Error(data.detail || `请求失败 (${response.status})`);
                }

                return await response.json();
            } catch (error) {
                if (error.message === 'Failed to fetch') {
                    console.warn('API请求失败，使用模拟数据');
                    return null;
                }
                throw error;
            }
        },

        get(endpoint) {
            return this.request(endpoint, { method: 'GET' });
        },

        post(endpoint, data) {
            return this.request(endpoint, {
                method: 'POST',
                body: JSON.stringify(data)
            });
        },

        put(endpoint, data) {
            return this.request(endpoint, {
                method: 'PUT',
                body: JSON.stringify(data)
            });
        },

        delete(endpoint) {
            return this.request(endpoint, { method: 'DELETE' });
        }
    };

    // ==================== 认证管理 ====================
    const auth = {
        async login(username, password) {
            try {
                const result = await api.post('/auth/login', { username, password });
                if (result && result.access_token) {
                    this.setToken(result.access_token);
                    this.setUser({ username, role: '管理员' });
                    return true;
                }
                throw new Error('登录失败');
            } catch (error) {
                if (error.message.includes('Failed to fetch')) {
                    this.setToken('mock-token-' + Date.now());
                    this.setUser({ username, role: '管理员' });
                    return true;
                }
                throw error;
            }
        },

        setToken(token) {
            state.token = token;
            localStorage.setItem(CONFIG.TOKEN_KEY, token);
        },

        setUser(user) {
            state.user = user;
            localStorage.setItem(CONFIG.USER_KEY, JSON.stringify(user));
        },

        logout() {
            state.token = null;
            state.user = null;
            localStorage.removeItem(CONFIG.TOKEN_KEY);
            localStorage.removeItem(CONFIG.USER_KEY);
            this.stopRefresh();
            document.getElementById('main-app').style.display = 'none';
            document.getElementById('login-page').style.display = 'flex';
        },

        isAuthenticated() {
            return !!state.token;
        },

        startRefresh() {
            this.stopRefresh();
            state.refreshTimer = setInterval(() => {
                if (state.currentPage === 'dashboard' || state.currentPage === 'monitor') {
                    pages[state.currentPage] && pages[state.currentPage].refresh && pages[state.currentPage].refresh();
                }
            }, CONFIG.REFRESH_INTERVAL);
        },

        stopRefresh() {
            if (state.refreshTimer) {
                clearInterval(state.refreshTimer);
                state.refreshTimer = null;
            }
        }
    };

    // ==================== Toast通知 ====================
    const toast = {
        show(message, type = 'info', title = '', duration = 3000) {
            const container = document.getElementById('toast-container');
            const id = utils.generateId();

            const icons = {
                success: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 11.08V12a10 10 0 11-5.93-9.14"/><polyline points="22 4 12 14.01 9 11.01"/></svg>',
                error: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/></svg>',
                warning: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>',
                info: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>'
            };

            const toastEl = document.createElement('div');
            toastEl.className = `toast ${type}`;
            toastEl.id = `toast-${id}`;
            toastEl.innerHTML = `
                <div class="toast-icon">${icons[type]}</div>
                <div class="toast-content">
                    ${title ? `<div class="toast-title">${title}</div>` : ''}
                    <div class="toast-message">${message}</div>
                </div>
                <button class="toast-close" onclick="toast.dismiss('${id}')">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
                </button>
            `;

            container.appendChild(toastEl);

            setTimeout(() => this.dismiss(id), duration);
        },

        dismiss(id) {
            const toastEl = document.getElementById(`toast-${id}`);
            if (toastEl) {
                toastEl.classList.add('removing');
                setTimeout(() => toastEl.remove(), 300);
            }
        },

        success(message, title) { this.show(message, 'success', title || '成功'); },
        error(message, title) { this.show(message, 'error', title || '错误'); },
        warning(message, title) { this.show(message, 'warning', title || '警告'); },
        info(message, title) { this.show(message, 'info', title || '提示'); }
    };

    window.toast = toast;

    // ==================== 模态框 ====================
    const modal = {
        show(options) {
            const container = document.getElementById('modal-container');
            const content = document.getElementById('modal-content');

            const {
                title = '',
                body = '',
                footer = '',
                size = '',
                onConfirm = null,
                onCancel = null,
                showCancel = true,
                confirmText = '确定',
                cancelText = '取消'
            } = typeof options === 'string' ? { body: options } : options;

            content.className = 'modal-content' + (size ? ' ' + size : '');

            content.innerHTML = `
                <div class="modal-header">
                    <h3 class="modal-title">${title}</h3>
                    <button class="modal-close" onclick="modal.close()">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
                    </button>
                </div>
                <div class="modal-body">${body}</div>
                <div class="modal-footer">
                    ${showCancel ? `<button class="btn btn-secondary" id="modal-cancel">${cancelText}</button>` : ''}
                    <button class="btn btn-primary" id="modal-confirm">${confirmText}</button>
                </div>
            `;

            container.style.display = 'flex';

            const cancelBtn = document.getElementById('modal-cancel');
            const confirmBtn = document.getElementById('modal-confirm');

            if (cancelBtn) {
                cancelBtn.onclick = () => {
                    this.close();
                    onCancel && onCancel();
                };
            }

            confirmBtn.onclick = () => {
                if (onConfirm) {
                    const result = onConfirm();
                    if (result !== false) this.close();
                } else {
                    this.close();
                }
            };

            document.querySelector('.modal-overlay').onclick = () => this.close();
        },

        confirm(message, onConfirm, title = '确认操作') {
            this.show({
                title,
                body: `<p style="font-size:14px;color:var(--text-secondary);">${message}</p>`,
                onConfirm,
                confirmText: '确认',
                cancelText: '取消'
            });
        },

        close() {
            document.getElementById('modal-container').style.display = 'none';
        }
    };

    window.modal = modal;

    // ==================== 加载状态 ====================
    const loading = {
        show(container) {
            const el = typeof container === 'string' ? document.getElementById(container) : container;
            if (!el) return;
            el.innerHTML = `
                <div class="loading-container">
                    <div class="loading-spinner"></div>
                    <div class="loading-text">加载中...</div>
                </div>
            `;
        },

        hide(container) {
        }
    };

    // ==================== 简单图表绘制 ====================
    function drawLineChart(canvas, data, options = {}) {
        const ctx = canvas.getContext('2d');
        const width = canvas.width = canvas.offsetWidth * 2;
        const height = canvas.height = canvas.offsetHeight * 2;
        ctx.scale(2, 2);

        const w = canvas.offsetWidth;
        const h = canvas.offsetHeight;
        const padding = { top: 20, right: 20, bottom: 30, left: 50 };
        const chartW = w - padding.left - padding.right;
        const chartH = h - padding.top - padding.bottom;

        const maxVal = Math.max(...data, 100);
        const minVal = 0;

        ctx.clearRect(0, 0, w, h);

        ctx.strokeStyle = '#E5E6EB';
        ctx.lineWidth = 1;

        for (let i = 0; i <= 4; i++) {
            const y = padding.top + (chartH / 4) * i;
            ctx.beginPath();
            ctx.moveTo(padding.left, y);
            ctx.lineTo(w - padding.right, y);
            ctx.stroke();

            ctx.fillStyle = '#86909C';
            ctx.font = '11px Inter, sans-serif';
            ctx.textAlign = 'right';
            ctx.fillText(Math.round(maxVal - (maxVal - minVal) * (i / 4)) + '%', padding.left - 8, y + 4);
        }

        if (data.length < 2) return;

        const gradient = ctx.createLinearGradient(0, padding.top, 0, h - padding.bottom);
        gradient.addColorStop(0, 'rgba(22, 93, 255, 0.3)');
        gradient.addColorStop(1, 'rgba(22, 93, 255, 0)');

        ctx.beginPath();
        ctx.moveTo(padding.left, h - padding.bottom);

        data.forEach((val, i) => {
            const x = padding.left + (chartW / (data.length - 1)) * i;
            const y = padding.top + chartH - (chartH * (val - minVal)) / (maxVal - minVal);
            if (i === 0) {
                ctx.lineTo(x, y);
            } else {
                ctx.lineTo(x, y);
            }
        });

        ctx.lineTo(w - padding.right, h - padding.bottom);
        ctx.closePath();
        ctx.fillStyle = gradient;
        ctx.fill();

        ctx.beginPath();
        data.forEach((val, i) => {
            const x = padding.left + (chartW / (data.length - 1)) * i;
            const y = padding.top + chartH - (chartH * (val - minVal)) / (maxVal - minVal);
            if (i === 0) {
                ctx.moveTo(x, y);
            } else {
                ctx.lineTo(x, y);
            }
        });

        ctx.strokeStyle = options.color || '#165DFF';
        ctx.lineWidth = 2;
        ctx.stroke();

        const lastVal = data[data.length - 1];
        const lastX = w - padding.right;
        const lastY = padding.top + chartH - (chartH * (lastVal - minVal)) / (maxVal - minVal);

        ctx.beginPath();
        ctx.arc(lastX, lastY, 4, 0, Math.PI * 2);
        ctx.fillStyle = options.color || '#165DFF';
        ctx.fill();
        ctx.strokeStyle = '#fff';
        ctx.lineWidth = 2;
        ctx.stroke();
    }

    // ==================== 页面模块 ====================
    const pages = {
        dashboard: {
            title: '仪表盘',
            render() {
                const content = document.getElementById('content-area');
                content.innerHTML = `
                    <div class="grid grid-4 mb-24">
                        <div class="stat-card">
                            <div class="stat-card-header">
                                <span class="stat-card-title">CPU使用率</span>
                                <div class="stat-card-icon">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="4" y="4" width="16" height="16" rx="2"/><rect x="9" y="9" width="6" height="6"/><line x1="9" y1="1" x2="9" y2="4"/><line x1="15" y1="1" x2="15" y2="4"/><line x1="9" y1="20" x2="9" y2="23"/><line x1="15" y1="20" x2="15" y2="23"/><line x1="20" y1="9" x2="23" y2="9"/><line x1="20" y1="14" x2="23" y2="14"/><line x1="1" y1="9" x2="4" y2="9"/><line x1="1" y1="14" x2="4" y2="14"/></svg>
                                </div>
                            </div>
                            <div class="stat-card-value" id="cpu-value">45%</div>
                            <div class="progress-bar mb-8"><div class="progress-fill" id="cpu-bar" style="width:45%"></div></div>
                            <div class="stat-card-footer">
                                <span class="stat-trend up"><svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="23 6 13.5 15.5 8.5 10.5 1 18"/><polyline points="17 6 23 6 23 12"/></svg> 2.3%</span>
                                <span class="stat-label">较上小时</span>
                            </div>
                        </div>
                        <div class="stat-card success">
                            <div class="stat-card-header">
                                <span class="stat-card-title">内存使用</span>
                                <div class="stat-card-icon">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="5" y="2" width="14" height="20" rx="2" ry="2"/><line x1="12" y1="18" x2="12.01" y2="18"/></svg>
                                </div>
                            </div>
                            <div class="stat-card-value" id="mem-value">62%</div>
                            <div class="progress-bar mb-8"><div class="progress-fill success" id="mem-bar" style="width:62%"></div></div>
                            <div class="stat-card-footer">
                                <span class="stat-trend down"><svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="23 18 13.5 8.5 8.5 13.5 1 6"/><polyline points="17 18 23 18 23 12"/></svg> 1.2%</span>
                                <span class="stat-label">较上小时</span>
                            </div>
                        </div>
                        <div class="stat-card warning">
                            <div class="stat-card-header">
                                <span class="stat-card-title">磁盘使用</span>
                                <div class="stat-card-icon">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"/><path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"/></svg>
                                </div>
                            </div>
                            <div class="stat-card-value" id="disk-value">85%</div>
                            <div class="progress-bar mb-8"><div class="progress-fill warning" id="disk-bar" style="width:85%"></div></div>
                            <div class="stat-card-footer">
                                <span class="stat-label text-warning">需要关注</span>
                            </div>
                        </div>
                        <div class="stat-card secondary">
                            <div class="stat-card-header">
                                <span class="stat-card-title">运行服务</span>
                                <div class="stat-card-icon">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="2" y="2" width="20" height="8" rx="2" ry="2"/><rect x="2" y="14" width="20" height="8" rx="2" ry="2"/><line x1="6" y1="6" x2="6.01" y2="6"/><line x1="6" y1="18" x2="6.01" y2="18"/></svg>
                                </div>
                            </div>
                            <div class="stat-card-value" id="service-count">7/8</div>
                            <div class="stat-card-footer">
                                <span class="stat-label">在线服务数</span>
                            </div>
                        </div>
                    </div>

                    <div class="grid grid-2 mb-24">
                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">服务状态</span>
                                <a href="#" onclick="router.navigate('services'); return false;" style="font-size:13px;">查看全部 →</a>
                            </div>
                            <div class="card-body p-0" id="service-list-mini"></div>
                        </div>
                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">最近告警</span>
                                <a href="#" onclick="router.navigate('monitor'); return false;" style="font-size:13px;">查看全部 →</a>
                            </div>
                            <div class="card-body">
                                <div class="alert-list" id="alert-list"></div>
                            </div>
                        </div>
                    </div>

                    <div class="card">
                        <div class="card-header">
                            <span class="card-title">最近部署</span>
                            <a href="#" onclick="router.navigate('deploy'); return false;" style="font-size:13px;">查看全部 →</a>
                        </div>
                        <div class="card-body p-0">
                            <div class="table-container">
                                <table class="data-table">
                                    <thead>
                                        <tr>
                                            <th>版本</th>
                                            <th>环境</th>
                                            <th>状态</th>
                                            <th>时间</th>
                                            <th>操作人</th>
                                            <th>备注</th>
                                        </tr>
                                    </thead>
                                    <tbody id="deploy-table"></tbody>
                                </table>
                            </div>
                        </div>
                    </div>
                `;

                this.updateData();
            },

            updateData() {
                const cpu = Math.round(30 + Math.random() * 40);
                const mem = Math.round(50 + Math.random() * 25);
                const disk = 85;
                const runningServices = mockData.services.filter(s => s.status === 'running').length;

                document.getElementById('cpu-value').textContent = cpu + '%';
                document.getElementById('cpu-bar').style.width = cpu + '%';
                document.getElementById('cpu-bar').className = 'progress-fill' + (cpu > 80 ? ' danger' : cpu > 60 ? ' warning' : '');

                document.getElementById('mem-value').textContent = mem + '%';
                document.getElementById('mem-bar').style.width = mem + '%';

                document.getElementById('disk-value').textContent = disk + '%';
                document.getElementById('disk-bar').style.width = disk + '%';

                document.getElementById('service-count').textContent = `${runningServices}/${mockData.services.length}`;

                const serviceListEl = document.getElementById('service-list-mini');
                serviceListEl.innerHTML = mockData.services.slice(0, 5).map(s => `
                    <div class="service-item">
                        <div class="service-info">
                            <div class="service-name">${utils.escapeHtml(s.name)}</div>
                            <div class="service-desc">端口: ${s.port} · CPU: ${s.cpu}% · 内存: ${s.memory}MB</div>
                        </div>
                        <div class="service-status">
                            <span class="status-badge ${s.status}">${s.status === 'running' ? '运行中' : '已停止'}</span>
                        </div>
                    </div>
                `).join('');

                const alertListEl = document.getElementById('alert-list');
                alertListEl.innerHTML = mockData.alerts.slice(0, 4).map(a => `
                    <div class="alert-item ${a.level}">
                        <div class="alert-icon">
                            ${a.level === 'critical' ? '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>' :
                              a.level === 'warning' ? '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>' :
                              '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>'}
                        </div>
                        <div class="alert-content">
                            <div class="alert-title">${utils.escapeHtml(a.title)}</div>
                            <div class="alert-desc">${utils.escapeHtml(a.desc)}</div>
                        </div>
                        <div class="alert-time">${utils.formatTimeShort(a.time)}</div>
                    </div>
                `).join('');

                const deployTableEl = document.getElementById('deploy-table');
                deployTableEl.innerHTML = mockData.deployments.slice(0, 5).map(d => `
                    <tr>
                        <td><span class="font-weight-bold text-primary">${d.version}</span></td>
                        <td>${d.env}</td>
                        <td><span class="status-badge ${d.status}">${d.status === 'success' ? '成功' : '失败'}</span></td>
                        <td>${utils.formatTime(d.time)}</td>
                        <td>${d.operator}</td>
                        <td style="max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${utils.escapeHtml(d.commit)}</td>
                    </tr>
                `).join('');
            },

            refresh() {
                this.updateData();
            }
        },

        services: {
            title: '服务管理',
            render() {
                const content = document.getElementById('content-area');
                content.innerHTML = `
                    <div class="card">
                        <div class="card-header">
                            <span class="card-title">服务列表</span>
                            <div class="card-actions">
                                <button class="btn btn-primary btn-sm" onclick="pages.services.startAll()">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="5 3 19 12 5 21 5 3"/></svg>
                                    启动全部
                                </button>
                                <button class="btn btn-danger btn-sm" onclick="pages.services.stopAll()">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg>
                                    停止全部
                                </button>
                                <button class="btn btn-secondary btn-sm" onclick="pages.services.render()">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="23 4 23 10 17 10"/><polyline points="1 20 1 14 7 14"/><path d="M3.51 9a9 9 0 0114.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0020.49 15"/></svg>
                                    刷新
                                </button>
                            </div>
                        </div>
                        <div class="card-body p-0">
                            <div class="table-container">
                                <table class="data-table">
                                    <thead>
                                        <tr>
                                            <th>服务名称</th>
                                            <th>状态</th>
                                            <th>端口</th>
                                            <th>CPU</th>
                                            <th>内存</th>
                                            <th>运行时间</th>
                                            <th>操作</th>
                                        </tr>
                                    </thead>
                                    <tbody id="services-table"></tbody>
                                </table>
                            </div>
                        </div>
                    </div>
                    <div id="service-detail-modal" style="display:none;"></div>
                `;
                this.updateTable();
            },

            updateTable() {
                const tbody = document.getElementById('services-table');
                tbody.innerHTML = mockData.services.map(s => `
                    <tr>
                        <td>
                            <div class="font-weight-bold">${utils.escapeHtml(s.name)}</div>
                            <div class="text-muted" style="font-size:12px;">${utils.escapeHtml(s.desc)}</div>
                        </td>
                        <td><span class="status-badge ${s.status}">${s.status === 'running' ? '运行中' : '已停止'}</span></td>
                        <td>${s.port}</td>
                        <td>
                            ${s.status === 'running' ? `
                                <div style="display:flex;align-items:center;gap:8px;">
                                    <div class="progress-bar progress-sm" style="width:80px;"><div class="progress-fill" style="width:${s.cpu}%"></div></div>
                                    <span>${s.cpu}%</span>
                                </div>
                            ` : '-'}
                        </td>
                        <td>${s.status === 'running' ? s.memory + 'MB' : '-'}</td>
                        <td>${s.status === 'running' ? utils.formatUptime(s.uptime) : '-'}</td>
                        <td>
                            <div class="table-actions">
                                ${s.status === 'stopped' ? `
                                    <button class="btn btn-success btn-sm" onclick="pages.services.start(${s.id})">启动</button>
                                ` : `
                                    <button class="btn btn-warning btn-sm" onclick="pages.services.restart(${s.id})">重启</button>
                                    <button class="btn btn-danger btn-sm" onclick="pages.services.stop(${s.id})">停止</button>
                                `}
                                <button class="btn btn-secondary btn-sm" onclick="pages.services.showLogs(${s.id})">日志</button>
                            </div>
                        </td>
                    </tr>
                `).join('');
            },

            start(id) {
                const service = mockData.services.find(s => s.id === id);
                if (service) {
                    toast.info(`正在启动 ${service.name}...`);
                    setTimeout(() => {
                        service.status = 'running';
                        service.cpu = Math.round(5 + Math.random() * 20);
                        service.memory = Math.round(64 + Math.random() * 448);
                        service.uptime = 0;
                        this.updateTable();
                        toast.success(`${service.name} 启动成功`);
                    }, 1000);
                }
            },

            stop(id) {
                const service = mockData.services.find(s => s.id === id);
                if (service) {
                    modal.confirm(`确定要停止服务 ${service.name} 吗？`, () => {
                        toast.info(`正在停止 ${service.name}...`);
                        setTimeout(() => {
                            service.status = 'stopped';
                            service.cpu = 0;
                            service.memory = 0;
                            service.uptime = 0;
                            this.updateTable();
                            toast.success(`${service.name} 已停止`);
                        }, 1000);
                    });
                }
            },

            restart(id) {
                const service = mockData.services.find(s => s.id === id);
                if (service) {
                    modal.confirm(`确定要重启服务 ${service.name} 吗？`, () => {
                        toast.info(`正在重启 ${service.name}...`);
                        setTimeout(() => {
                            service.cpu = Math.round(5 + Math.random() * 20);
                            service.memory = Math.round(64 + Math.random() * 448);
                            service.uptime = 0;
                            this.updateTable();
                            toast.success(`${service.name} 重启成功`);
                        }, 1500);
                    });
                }
            },

            startAll() {
                toast.info('正在启动所有服务...');
                setTimeout(() => {
                    mockData.services.forEach(s => {
                        if (s.status === 'stopped') {
                            s.status = 'running';
                            s.cpu = Math.round(5 + Math.random() * 20);
                            s.memory = Math.round(64 + Math.random() * 448);
                            s.uptime = 0;
                        }
                    });
                    this.updateTable();
                    toast.success('所有服务已启动');
                }, 2000);
            },

            stopAll() {
                modal.confirm('确定要停止所有服务吗？这可能导致系统不可用！', () => {
                    toast.info('正在停止所有服务...');
                    setTimeout(() => {
                        mockData.services.forEach(s => {
                            s.status = 'stopped';
                            s.cpu = 0;
                            s.memory = 0;
                            s.uptime = 0;
                        });
                        this.updateTable();
                        toast.success('所有服务已停止');
                    }, 2000);
                }, '危险操作');
            },

            showLogs(id) {
                const service = mockData.services.find(s => s.id === id);
                if (!service) return;

                const logs = [
                    `[${utils.formatTime()}] [INFO] ${service.name} 服务运行正常`,
                    `[${utils.formatTime(new Date(Date.now() - 60000))}] [INFO] 处理请求: GET /api/health`,
                    `[${utils.formatTime(new Date(Date.now() - 120000))}] [DEBUG] 数据库查询耗时: 45ms`,
                    `[${utils.formatTime(new Date(Date.now() - 180000))}] [INFO] 连接池状态: 10/50`,
                    `[${utils.formatTime(new Date(Date.now() - 240000))}] [WARN] 慢查询警告: SELECT * FROM large_table`,
                    `[${utils.formatTime(new Date(Date.now() - 300000))}] [INFO] 缓存命中率: 98.5%`
                ];

                modal.show({
                    title: `${service.name} - 日志`,
                    size: 'modal-lg',
                    body: `
                        <div style="background:#1D2129;border-radius:8px;padding:16px;font-family:'Consolas',monospace;font-size:13px;color:#C9CDD4;max-height:400px;overflow-y:auto;">
                            ${logs.map(l => `<div>${utils.escapeHtml(l)}</div>`).join('')}
                        </div>
                    `,
                    showCancel: false,
                    confirmText: '关闭'
                });
            }
        },

        deploy: {
            title: '部署管理',
            render() {
                const content = document.getElementById('content-area');
                content.innerHTML = `
                    <div class="grid grid-2">
                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">新建部署</span>
                            </div>
                            <div class="card-body">
                                <form id="deploy-form">
                                    <div class="form-group">
                                        <label class="form-label">项目</label>
                                        <select class="form-control" id="deploy-project">
                                            <option value="manufacturing-base">制造平台主应用</option>
                                            <option value="api-gateway">API网关</option>
                                            <option value="auth-service">认证服务</option>
                                        </select>
                                    </div>
                                    <div class="form-row">
                                        <div class="form-group">
                                            <label class="form-label">环境</label>
                                            <select class="form-control" id="deploy-env">
                                                <option value="production">生产环境</option>
                                                <option value="staging">测试环境</option>
                                            </select>
                                        </div>
                                        <div class="form-group">
                                            <label class="form-label">版本标签</label>
                                            <input type="text" class="form-control" id="deploy-version" placeholder="如: v2.3.2" value="v2.3.2">
                                        </div>
                                    </div>
                                    <div class="form-group">
                                        <label class="form-label">部署说明</label>
                                        <textarea class="form-control" id="deploy-desc" placeholder="请输入部署说明...">修复已知问题，优化性能</textarea>
                                    </div>
                                    <button type="submit" class="btn btn-primary w-100">
                                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 2v10m0 0l-4-4m4 4l4-4"/><path d="M5 18v2a2 2 0 002 2h10a2 2 0 002-2v-2"/></svg>
                                        开始部署
                                    </button>
                                </form>
                            </div>
                        </div>

                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">部署统计</span>
                            </div>
                            <div class="card-body">
                                <div class="grid grid-2">
                                    <div class="stat-card secondary">
                                        <div class="stat-card-header">
                                            <span class="stat-card-title">今日部署</span>
                                        </div>
                                        <div class="stat-card-value">3</div>
                                    </div>
                                    <div class="stat-card success">
                                        <div class="stat-card-header">
                                            <span class="stat-card-title">成功率</span>
                                        </div>
                                        <div class="stat-card-value">95%</div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>

                    <div class="card mt-24">
                        <div class="card-header">
                            <span class="card-title">部署历史</span>
                            <div class="card-actions">
                                <button class="btn btn-secondary btn-sm" onclick="pages.deploy.render()">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="23 4 23 10 17 10"/><polyline points="1 20 1 14 7 14"/><path d="M3.51 9a9 9 0 0114.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0020.49 15"/></svg>
                                    刷新
                                </button>
                            </div>
                        </div>
                        <div class="card-body p-0">
                            <div class="table-container">
                                <table class="data-table">
                                    <thead>
                                        <tr>
                                            <th>版本</th>
                                            <th>环境</th>
                                            <th>状态</th>
                                            <th>部署时间</th>
                                            <th>操作人</th>
                                            <th>提交信息</th>
                                            <th>操作</th>
                                        </tr>
                                    </thead>
                                    <tbody id="deploy-history-table"></tbody>
                                </table>
                            </div>
                        </div>
                    </div>
                `;

                document.getElementById('deploy-form').onsubmit = (e) => {
                    e.preventDefault();
                    this.doDeploy();
                };

                this.updateTable();
            },

            updateTable() {
                const tbody = document.getElementById('deploy-history-table');
                tbody.innerHTML = mockData.deployments.map(d => `
                    <tr>
                        <td><span class="font-weight-bold text-primary">${d.version}</span></td>
                        <td>${d.env === 'production' ? '生产' : '测试'}</td>
                        <td><span class="status-badge ${d.status}">${d.status === 'success' ? '成功' : '失败'}</span></td>
                        <td>${utils.formatTime(d.time)}</td>
                        <td>${d.operator}</td>
                        <td style="max-width:250px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${utils.escapeHtml(d.commit)}</td>
                        <td>
                            <div class="table-actions">
                                ${d.status === 'success' ? `
                                    <button class="btn btn-warning btn-sm" onclick="pages.deploy.rollback(${d.id})">回滚</button>
                                ` : ''}
                            </div>
                        </td>
                    </tr>
                `).join('');
            },

            doDeploy() {
                const version = document.getElementById('deploy-version').value;
                const env = document.getElementById('deploy-env').value;
                const desc = document.getElementById('deploy-desc').value;

                if (!version) {
                    toast.error('请输入版本标签');
                    return;
                }

                modal.confirm(`确定要部署 ${version} 到${env === 'production' ? '生产' : '测试'}环境吗？`, () => {
                    toast.info('正在部署...');

                    setTimeout(() => {
                        mockData.deployments.unshift({
                            id: Date.now(),
                            version,
                            env,
                            status: 'success',
                            time: new Date(),
                            operator: state.user?.username || 'admin',
                            commit: desc
                        });
                        this.updateTable();
                        toast.success(`版本 ${version} 部署成功`);
                    }, 2000);
                }, '确认部署');
            },

            rollback(id) {
                const deploy = mockData.deployments.find(d => d.id === id);
                if (!deploy) return;

                modal.confirm(`确定要回滚到版本 ${deploy.version} 吗？`, () => {
                    toast.info(`正在回滚到 ${deploy.version}...`);
                    setTimeout(() => {
                        toast.success(`已回滚到 ${deploy.version}`);
                    }, 1500);
                }, '确认回滚');
            }
        },

        monitor: {
            title: '实时监控',
            render() {
                const content = document.getElementById('content-area');
                content.innerHTML = `
                    <div class="grid grid-2 mb-24">
                        <div class="chart-container">
                            <div class="chart-header">
                                <span class="chart-title">CPU使用率</span>
                                <span class="metric-value" id="cpu-monitor-value" style="color:#165DFF;">0%</span>
                            </div>
                            <div class="chart-canvas"><canvas id="cpu-chart"></canvas></div>
                        </div>
                        <div class="chart-container">
                            <div class="chart-header">
                                <span class="chart-title">内存使用率</span>
                                <span class="metric-value" id="mem-monitor-value" style="color:#00B42A;">0%</span>
                            </div>
                            <div class="chart-canvas"><canvas id="mem-chart"></canvas></div>
                        </div>
                    </div>

                    <div class="grid grid-2 mb-24">
                        <div class="chart-container">
                            <div class="chart-header">
                                <span class="chart-title">磁盘使用率</span>
                                <span class="metric-value" id="disk-monitor-value" style="color:#FF7D00;">0%</span>
                            </div>
                            <div class="chart-canvas"><canvas id="disk-chart"></canvas></div>
                        </div>
                        <div class="chart-container">
                            <div class="chart-header">
                                <span class="chart-title">网络流量 (Mbps)</span>
                                <span class="metric-value" id="net-monitor-value" style="color:#0FC6C2;">0</span>
                            </div>
                            <div class="chart-canvas"><canvas id="net-chart"></canvas></div>
                        </div>
                    </div>

                    <div class="grid grid-2">
                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">系统信息</span>
                            </div>
                            <div class="card-body">
                                <div style="display:flex;flex-direction:column;gap:16px;">
                                    <div class="d-flex justify-content-between">
                                        <span class="text-muted">主机名</span>
                                        <span class="font-weight-bold">${mockData.systemInfo.hostname}</span>
                                    </div>
                                    <div class="d-flex justify-content-between">
                                        <span class="text-muted">操作系统</span>
                                        <span>${mockData.systemInfo.os}</span>
                                    </div>
                                    <div class="d-flex justify-content-between">
                                        <span class="text-muted">内核版本</span>
                                        <span>${mockData.systemInfo.kernel}</span>
                                    </div>
                                    <div class="d-flex justify-content-between">
                                        <span class="text-muted">CPU核心</span>
                                        <span>${mockData.systemInfo.cpuCores} 核</span>
                                    </div>
                                    <div class="d-flex justify-content-between">
                                        <span class="text-muted">总内存</span>
                                        <span>${utils.formatBytes(mockData.systemInfo.totalMemory * 1024 * 1024)}</span>
                                    </div>
                                    <div class="d-flex justify-content-between">
                                        <span class="text-muted">运行时间</span>
                                        <span>${utils.formatUptime(mockData.systemInfo.uptime)}</span>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">服务健康状态</span>
                            </div>
                            <div class="card-body" id="health-status"></div>
                        </div>
                    </div>
                `;

                state.metricsHistory = {
                    cpu: [],
                    memory: [],
                    disk: [],
                    network: []
                };

                this.startMonitoring();
            },

            startMonitoring() {
                if (state.monitorTimer) clearInterval(state.monitorTimer);

                const update = () => {
                    const cpu = Math.round(30 + Math.random() * 40);
                    const mem = Math.round(50 + Math.random() * 25);
                    const disk = 85;
                    const net = Math.round(10 + Math.random() * 90);

                    const maxPoints = 30;
                    state.metricsHistory.cpu.push(cpu);
                    state.metricsHistory.memory.push(mem);
                    state.metricsHistory.disk.push(disk);
                    state.metricsHistory.network.push(net);

                    if (state.metricsHistory.cpu.length > maxPoints) state.metricsHistory.cpu.shift();
                    if (state.metricsHistory.memory.length > maxPoints) state.metricsHistory.memory.shift();
                    if (state.metricsHistory.disk.length > maxPoints) state.metricsHistory.disk.shift();
                    if (state.metricsHistory.network.length > maxPoints) state.metricsHistory.network.shift();

                    const cpuEl = document.getElementById('cpu-monitor-value');
                    const memEl = document.getElementById('mem-monitor-value');
                    const diskEl = document.getElementById('disk-monitor-value');
                    const netEl = document.getElementById('net-monitor-value');

                    if (cpuEl) cpuEl.textContent = cpu + '%';
                    if (memEl) memEl.textContent = mem + '%';
                    if (diskEl) diskEl.textContent = disk + '%';
                    if (netEl) netEl.textContent = net + ' Mbps';

                    const cpuCanvas = document.getElementById('cpu-chart');
                    const memCanvas = document.getElementById('mem-chart');
                    const diskCanvas = document.getElementById('disk-chart');
                    const netCanvas = document.getElementById('net-chart');

                    if (cpuCanvas) drawLineChart(cpuCanvas, state.metricsHistory.cpu, { color: '#165DFF' });
                    if (memCanvas) drawLineChart(memCanvas, state.metricsHistory.memory, { color: '#00B42A' });
                    if (diskCanvas) drawLineChart(diskCanvas, state.metricsHistory.disk, { color: '#FF7D00' });
                    if (netCanvas) drawLineChart(netCanvas, state.metricsHistory.network, { color: '#0FC6C2' });

                    const healthEl = document.getElementById('health-status');
                    if (healthEl) {
                        healthEl.innerHTML = mockData.services.map(s => `
                            <div class="d-flex align-items-center justify-content-between mb-16">
                                <div class="d-flex align-items-center gap-12">
                                    <span class="status-dot" style="background:${s.status === 'running' ? 'var(--success)' : 'var(--info)'};width:10px;height:10px;border-radius:50%;display:inline-block;"></span>
                                    <span>${utils.escapeHtml(s.name)}</span>
                                </div>
                                <span class="status-badge ${s.status}">${s.status === 'running' ? '健康' : '离线'}</span>
                            </div>
                        `).join('');
                    }
                };

                update();
                state.monitorTimer = setInterval(update, 2000);
            },

            stopMonitoring() {
                if (state.monitorTimer) {
                    clearInterval(state.monitorTimer);
                    state.monitorTimer = null;
                }
            },

            refresh() {
                this.startMonitoring();
            }
        },

        logs: {
            title: '日志中心',
            render() {
                const content = document.getElementById('content-area');
                content.innerHTML = `
                    <div class="card">
                        <div class="card-header">
                            <span class="card-title">日志查询</span>
                            <div class="card-actions">
                                <button class="btn btn-secondary btn-sm" id="live-log-toggle">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="5 3 19 12 5 21 5 3"/></svg>
                                    实时日志
                                </button>
                                <button class="btn btn-primary btn-sm" onclick="pages.logs.exportLogs()">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
                                    导出
                                </button>
                            </div>
                        </div>
                        <div class="card-body">
                            <div class="log-filters">
                                <div class="log-filter-group" style="flex:1;">
                                    <input type="text" class="form-control" id="log-search" placeholder="搜索日志内容..." style="min-width:200px;">
                                </div>
                                <div class="log-filter-group">
                                    <select class="form-control" id="log-level" style="width:120px;">
                                        <option value="">全部级别</option>
                                        <option value="info">INFO</option>
                                        <option value="warn">WARN</option>
                                        <option value="error">ERROR</option>
                                        <option value="debug">DEBUG</option>
                                    </select>
                                </div>
                                <div class="log-filter-group">
                                    <select class="form-control" id="log-service" style="width:160px;">
                                        <option value="">全部服务</option>
                                        ${mockData.services.map(s => `<option value="${s.name}">${s.name}</option>`).join('')}
                                    </select>
                                </div>
                                <button class="btn btn-secondary" onclick="pages.logs.applyFilter()">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3"/></svg>
                                    筛选
                                </button>
                            </div>
                            <div class="log-list" id="log-list" style="max-height:500px;overflow-y:auto;"></div>
                        </div>
                    </div>
                `;

                this.isLive = false;
                this.logs = [...mockData.logs];
                this.updateLogList();

                document.getElementById('log-search').addEventListener('input', utils.debounce(() => this.applyFilter(), 300));
                document.getElementById('live-log-toggle').onclick = () => this.toggleLive();
            },

            updateLogList() {
                const search = document.getElementById('log-search')?.value.toLowerCase() || '';
                const level = document.getElementById('log-level')?.value || '';
                const service = document.getElementById('log-service')?.value || '';

                let filtered = this.logs.filter(log => {
                    if (search && !log.message.toLowerCase().includes(search)) return false;
                    if (level && log.level !== level) return false;
                    if (service && !log.message.includes(service)) return false;
                    return true;
                });

                const listEl = document.getElementById('log-list');
                if (filtered.length === 0) {
                    listEl.innerHTML = `
                        <div class="empty-state">
                            <div class="empty-state-title">暂无日志</div>
                            <div class="empty-state-description">没有找到符合条件的日志记录</div>
                        </div>
                    `;
                    return;
                }

                listEl.innerHTML = filtered.map(log => `
                    <div class="log-item">
                        <span class="log-time">${utils.formatTime(log.time)}</span>
                        <span class="log-level ${log.level}">${log.level.toUpperCase()}</span>
                        <span class="log-message">${utils.escapeHtml(log.message)}</span>
                    </div>
                `).join('');

                listEl.scrollTop = listEl.scrollHeight;
            },

            applyFilter() {
                this.updateLogList();
            },

            toggleLive() {
                this.isLive = !this.isLive;
                const btn = document.getElementById('live-log-toggle');

                if (this.isLive) {
                    btn.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg> 暂停';
                    toast.info('实时日志已开启');

                    this.liveTimer = setInterval(() => {
                        const messages = [
                            '[api-gateway] 收到新的请求',
                            '[auth-service] 用户登录成功',
                            '[manufacturing-service] 订单创建成功',
                            '[database] 查询执行完成',
                            '[redis] 缓存更新',
                            '[nginx] 请求转发'
                        ];
                        const levels = ['info', 'info', 'info', 'debug', 'info', 'info'];

                        const idx = Math.floor(Math.random() * messages.length);
                        this.logs.push({
                            time: new Date(),
                            level: levels[idx],
                            message: messages[idx]
                        });

                        if (this.logs.length > 500) this.logs.shift();
                        this.updateLogList();
                    }, 1500);
                } else {
                    btn.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="5 3 19 12 5 21 5 3"/></svg> 实时日志';
                    toast.info('实时日志已暂停');
                    if (this.liveTimer) {
                        clearInterval(this.liveTimer);
                        this.liveTimer = null;
                    }
                }
            },

            exportLogs() {
                toast.success('日志导出成功');
            }
        },

        backup: {
            title: '备份恢复',
            render() {
                const content = document.getElementById('content-area');
                content.innerHTML = `
                    <div class="grid grid-2 mb-24">
                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">立即备份</span>
                            </div>
                            <div class="card-body">
                                <p class="text-muted mb-16">创建数据库和应用程序的完整备份</p>
                                <div class="form-group">
                                    <label class="form-label">备份名称</label>
                                    <input type="text" class="form-control" id="backup-name" placeholder="可选，留空自动生成">
                                </div>
                                <div class="form-group">
                                    <label class="form-label">备份类型</label>
                                    <select class="form-control" id="backup-type">
                                        <option value="full">完整备份</option>
                                        <option value="db">仅数据库</option>
                                        <option value="files">仅文件</option>
                                    </select>
                                </div>
                                <button class="btn btn-primary w-100" onclick="pages.backup.createBackup()">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
                                    创建备份
                                </button>
                            </div>
                        </div>

                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">备份设置</span>
                            </div>
                            <div class="card-body">
                                <div class="form-group">
                                    <label class="form-label">自动备份</label>
                                    <select class="form-control">
                                        <option value="daily" selected>每日备份</option>
                                        <option value="weekly">每周备份</option>
                                        <option value="manual">手动备份</option>
                                    </select>
                                </div>
                                <div class="form-group">
                                    <label class="form-label">保留份数</label>
                                    <input type="number" class="form-control" value="7" min="1" max="30">
                                    <div class="form-help">超过保留份数的备份将自动删除</div>
                                </div>
                                <div class="form-group">
                                    <label class="form-label">备份路径</label>
                                    <input type="text" class="form-control" value="/data/backups" readonly>
                                </div>
                            </div>
                        </div>
                    </div>

                    <div class="card">
                        <div class="card-header">
                            <span class="card-title">备份列表</span>
                            <div class="card-actions">
                                <button class="btn btn-secondary btn-sm" onclick="pages.backup.render()">
                                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="23 4 23 10 17 10"/><polyline points="1 20 1 14 7 14"/><path d="M3.51 9a9 9 0 0114.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0020.49 15"/></svg>
                                    刷新
                                </button>
                            </div>
                        </div>
                        <div class="card-body" id="backup-list"></div>
                    </div>
                `;

                this.updateList();
            },

            updateList() {
                const listEl = document.getElementById('backup-list');
                listEl.innerHTML = mockData.backups.map(b => `
                    <div class="backup-item">
                        <div class="backup-info">
                            <div class="backup-name">${utils.escapeHtml(b.name)}</div>
                            <div class="backup-meta">
                                <span>${utils.formatBytes(b.size * 1024 * 1024)}</span>
                                <span>${b.type === 'auto' ? '自动备份' : '手动备份'}</span>
                                <span>${utils.formatTime(b.time)}</span>
                            </div>
                        </div>
                        <div class="backup-actions">
                            <button class="btn btn-success btn-sm" onclick="pages.backup.restore(${b.id})">恢复</button>
                            <button class="btn btn-secondary btn-sm" onclick="pages.backup.download(${b.id})">下载</button>
                            <button class="btn btn-danger btn-sm" onclick="pages.backup.delete(${b.id})">删除</button>
                        </div>
                    </div>
                `).join('');
            },

            createBackup() {
                const name = document.getElementById('backup-name').value;
                const type = document.getElementById('backup-type').value;

                toast.info('正在创建备份，请勿关闭页面...');

                setTimeout(() => {
                    mockData.backups.unshift({
                        id: Date.now(),
                        name: name || `backup_${new Date().toISOString().replace(/[:.]/g, '').slice(0, 15)}`,
                        size: Math.round(2000 + Math.random() * 800),
                        time: new Date(),
                        type: 'manual',
                        status: 'success'
                    });
                    this.updateList();
                    toast.success('备份创建成功');
                }, 2000);
            },

            restore(id) {
                const backup = mockData.backups.find(b => b.id === id);
                if (!backup) return;

                modal.confirm(`确定要从备份 ${backup.name} 恢复吗？这将覆盖当前数据！`, () => {
                    toast.warning('正在恢复，系统将暂时不可用...');
                    setTimeout(() => {
                        toast.success('数据恢复成功');
                    }, 3000);
                }, '确认恢复');
            },

            download(id) {
                toast.success('备份下载已开始');
            },

            delete(id) {
                const backup = mockData.backups.find(b => b.id === id);
                if (!backup) return;

                modal.confirm(`确定要删除备份 ${backup.name} 吗？此操作不可恢复。`, () => {
                    mockData.backups = mockData.backups.filter(b => b.id !== id);
                    this.updateList();
                    toast.success('备份已删除');
                }, '确认删除');
            }
        },

        terminal: {
            title: 'Web终端',
            render() {
                const content = document.getElementById('content-area');
                content.innerHTML = `
                    <div class="terminal-container">
                        <div class="terminal-header">
                            <div class="terminal-btn close"></div>
                            <div class="terminal-btn minimize"></div>
                            <div class="terminal-btn maximize"></div>
                            <div class="terminal-title">root@prod-server-01: ~</div>
                            <div style="width:52px;"></div>
                        </div>
                        <div class="terminal-body" id="terminal-output">
                            <div class="terminal-output">Welcome to DevOps Terminal v1.0</div>
                            <div class="terminal-output">System: Ubuntu 22.04 LTS</div>
                            <div class="terminal-output">Type 'help' for available commands.</div>
                            <div class="terminal-output">&nbsp;</div>
                        </div>
                        <div style="padding:0 16px 16px;">
                            <div class="terminal-line">
                                <span class="terminal-prompt">root@prod-server-01:~#</span>
                                <input type="text" class="terminal-input" id="terminal-input" autocomplete="off" autofocus>
                            </div>
                        </div>
                    </div>
                `;

                const input = document.getElementById('terminal-input');
                const output = document.getElementById('terminal-output');

                const commands = {
                    help: () => 'Available commands: help, ls, pwd, whoami, date, uptime, free, df, ps, clear, echo, uname, services',
                    ls: () => 'app  config  data  logs  backups  docker-compose.yml  README.md',
                    pwd: () => '/root',
                    whoami: () => 'root',
                    date: () => new Date().toString(),
                    uptime: () => ` ${utils.formatTimeShort()} up ${utils.formatUptime(mockData.systemInfo.uptime)}, 1 user, load average: 0.52, 0.58, 0.59`,
                    free: () => `              total        used        free      shared  buff/cache   available\nMem:       16384MB      8192MB      4096MB       256MB      4096MB      7000MB\nSwap:       2048MB         0MB      2048MB`,
                    df: () => `Filesystem      Size  Used Avail Use% Mounted on\n/dev/sda1       500G  425G   75G  85% /\ntmpfs           8.0G     0  8.0G   0% /dev/shm`,
                    ps: () => `  PID TTY          TIME CMD\n    1 ?        00:00:01 systemd\n  123 ?        00:00:05 nginx\n  456 ?        00:00:12 api-gateway\n  789 ?        00:00:08 postgres`,
                    uname: () => 'Linux prod-server-01 5.15.0-91-generic #101-Ubuntu SMP x86_64 GNU/Linux',
                    services: () => mockData.services.map(s => `${s.name.padEnd(25)} ${s.status === 'running' ? 'active' : 'inactive'}`).join('\n'),
                    clear: () => { output.innerHTML = ''; return null; }
                };

                const addOutput = (text, isCommand = false) => {
                    if (text === null) return;
                    const line = document.createElement('div');
                    line.className = 'terminal-output';
                    if (isCommand) {
                        line.innerHTML = `<span style="color:#0FC6C2;">root@prod-server-01:~#</span> ${utils.escapeHtml(text)}`;
                    } else {
                        line.innerHTML = utils.escapeHtml(text).replace(/\n/g, '<br>');
                    }
                    output.appendChild(line);
                    output.scrollTop = output.scrollHeight;
                };

                input.addEventListener('keydown', (e) => {
                    if (e.key === 'Enter') {
                        const cmd = input.value.trim();
                        addOutput(cmd, true);
                        input.value = '';

                        if (cmd) {
                            state.terminalHistory.push(cmd);
                            state.historyIndex = state.terminalHistory.length;

                            const [command, ...args] = cmd.split(' ');

                            if (command === 'echo') {
                                addOutput(args.join(' '));
                            } else if (commands[command]) {
                                const result = commands[command]();
                                if (result) addOutput(result);
                            } else {
                                addOutput(`bash: ${command}: command not found`);
                            }
                        }
                        addOutput('');
                    } else if (e.key === 'ArrowUp') {
                        e.preventDefault();
                        if (state.historyIndex > 0) {
                            state.historyIndex--;
                            input.value = state.terminalHistory[state.historyIndex] || '';
                        }
                    } else if (e.key === 'ArrowDown') {
                        e.preventDefault();
                        if (state.historyIndex < state.terminalHistory.length - 1) {
                            state.historyIndex++;
                            input.value = state.terminalHistory[state.historyIndex] || '';
                        } else {
                            state.historyIndex = state.terminalHistory.length;
                            input.value = '';
                        }
                    }
                });

                input.focus();
            }
        },

        settings: {
            title: '系统设置',
            render() {
                const content = document.getElementById('content-area');
                content.innerHTML = `
                    <div class="grid grid-2">
                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">基本设置</span>
                            </div>
                            <div class="card-body">
                                <div class="form-group">
                                    <label class="form-label">系统名称</label>
                                    <input type="text" class="form-control" value="DevOps智能运维平台">
                                </div>
                                <div class="form-group">
                                    <label class="form-label">管理员邮箱</label>
                                    <input type="email" class="form-control" value="a****@***********">
                                </div>
                                <div class="form-group">
                                    <label class="form-label">时区</label>
                                    <select class="form-control">
                                        <option value="Asia/Shanghai" selected>Asia/Shanghai (UTC+8)</option>
                                        <option value="UTC">UTC</option>
                                        <option value="America/New_York">America/New_York</option>
                                    </select>
                                </div>
                                <div class="form-group">
                                    <label class="form-label">语言</label>
                                    <select class="form-control">
                                        <option value="zh-CN" selected>简体中文</option>
                                        <option value="en-US">English</option>
                                    </select>
                                </div>
                                <button class="btn btn-primary" onclick="pages.settings.save()">保存设置</button>
                            </div>
                        </div>

                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">监控设置</span>
                            </div>
                            <div class="card-body">
                                <div class="form-group">
                                    <label class="form-label">数据刷新间隔</label>
                                    <select class="form-control" id="refresh-interval">
                                        <option value="10000">10秒</option>
                                        <option value="30000" selected>30秒</option>
                                        <option value="60000">1分钟</option>
                                        <option value="300000">5分钟</option>
                                    </select>
                                </div>
                                <div class="form-group">
                                    <label class="form-label">CPU告警阈值</label>
                                    <input type="number" class="form-control" value="80" min="0" max="100">
                                    <div class="form-help">CPU使用率超过此值时触发告警</div>
                                </div>
                                <div class="form-group">
                                    <label class="form-label">内存告警阈值</label>
                                    <input type="number" class="form-control" value="85" min="0" max="100">
                                </div>
                                <div class="form-group">
                                    <label class="form-label">磁盘告警阈值</label>
                                    <input type="number" class="form-control" value="90" min="0" max="100">
                                </div>
                                <button class="btn btn-primary" onclick="pages.settings.save()">保存设置</button>
                            </div>
                        </div>

                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">通知设置</span>
                            </div>
                            <div class="card-body">
                                <div class="form-group">
                                    <label style="display:flex;align-items:center;gap:8px;cursor:pointer;">
                                        <input type="checkbox" checked> 邮件通知
                                    </label>
                                </div>
                                <div class="form-group">
                                    <label style="display:flex;align-items:center;gap:8px;cursor:pointer;">
                                        <input type="checkbox"> 短信通知
                                    </label>
                                </div>
                                <div class="form-group">
                                    <label style="display:flex;align-items:center;gap:8px;cursor:pointer;">
                                        <input type="checkbox" checked> WebHook通知
                                    </label>
                                </div>
                                <div class="form-group">
                                    <label class="form-label">WebHook地址</label>
                                    <input type="text" class="form-control" value="https://hooks.example.com/devops" placeholder="请输入WebHook URL">
                                </div>
                                <button class="btn btn-primary" onclick="pages.settings.save()">保存设置</button>
                            </div>
                        </div>

                        <div class="card">
                            <div class="card-header">
                                <span class="card-title">安全设置</span>
                            </div>
                            <div class="card-body">
                                <div class="form-group">
                                    <label class="form-label">当前密码</label>
                                    <input type="password" class="form-control" placeholder="请输入当前密码">
                                </div>
                                <div class="form-group">
                                    <label class="form-label">新密码</label>
                                    <input type="password" class="form-control" placeholder="请输入新密码">
                                </div>
                                <div class="form-group">
                                    <label class="form-label">确认新密码</label>
                                    <input type="password" class="form-control" placeholder="请再次输入新密码">
                                </div>
                                <button class="btn btn-primary" onclick="toast.success('密码修改成功')">修改密码</button>
                                <div class="mt-24">
                                    <button class="btn btn-danger w-100" onclick="modal.confirm('确定要退出登录吗？', () => auth.logout())">退出登录</button>
                                </div>
                            </div>
                        </div>
                    </div>
                `;
            },

            save() {
                toast.success('设置已保存');
            }
        }
    };

    // ==================== 路由管理 ====================
    const router = {
        navigate(page) {
            if (!CONFIG.PAGES.includes(page)) {
                page = 'dashboard';
            }

            if (state.currentPage === 'monitor') {
                pages.monitor.stopMonitoring();
            }
            if (state.currentPage === 'logs' && pages.logs.liveTimer) {
                clearInterval(pages.logs.liveTimer);
            }

            state.currentPage = page;

            document.querySelectorAll('.nav-item').forEach(item => {
                item.classList.toggle('active', item.dataset.page === page);
            });

            document.getElementById('page-title').textContent = pages[page].title;
            pages[page].render();

            const statusEl = document.getElementById('system-status');
            const statusText = document.getElementById('status-text');
            const runningServices = mockData.services.filter(s => s.status === 'running').length;

            if (runningServices === mockData.services.length) {
                statusEl.className = 'status-indicator';
                statusText.textContent = '系统正常';
            } else if (runningServices >= mockData.services.length - 1) {
                statusEl.className = 'status-indicator warning';
                statusText.textContent = '部分服务异常';
            } else {
                statusEl.className = 'status-indicator error';
                statusText.textContent = '系统异常';
            }
        }
    };

    window.router = router;

    // ==================== 时间更新 ====================
    function updateDateTime() {
        const el = document.getElementById('datetime');
        if (el) {
            el.textContent = utils.formatTime();
        }
    }

    // ==================== 初始化 ====================
    function init() {
        if (auth.isAuthenticated()) {
            showMainApp();
        }

        const loginForm = document.getElementById('login-form');
        loginForm.addEventListener('submit', async (e) => {
            e.preventDefault();

            const username = document.getElementById('username').value;
            const password = document.getElementById('password').value;
            const errorEl = document.getElementById('login-error');
            const submitBtn = loginForm.querySelector('button[type="submit"]');
            const btnText = submitBtn.querySelector('.btn-text');
            const btnLoading = submitBtn.querySelector('.btn-loading');

            errorEl.style.display = 'none';
            btnText.style.display = 'none';
            btnLoading.style.display = 'inline-flex';
            submitBtn.disabled = true;

            try {
                await auth.login(username, password);
                showMainApp();
                toast.success('登录成功', '欢迎回来');
            } catch (error) {
                errorEl.textContent = error.message || '登录失败，请检查用户名和密码';
                errorEl.style.display = 'block';
            } finally {
                btnText.style.display = 'inline';
                btnLoading.style.display = 'none';
                submitBtn.disabled = false;
            }
        });

        document.getElementById('logout-btn').addEventListener('click', () => {
            modal.confirm('确定要退出登录吗？', () => {
                auth.logout();
                toast.info('已退出登录');
            });
        });

        document.querySelectorAll('.nav-item').forEach(item => {
            item.addEventListener('click', (e) => {
                e.preventDefault();
                router.navigate(item.dataset.page);
            });
        });

        document.getElementById('refresh-btn').addEventListener('click', () => {
            const page = pages[state.currentPage];
            if (page && page.refresh) {
                page.refresh();
                toast.success('数据已刷新');
            } else if (page && page.render) {
                page.render();
                toast.success('页面已刷新');
            }
        });

        setInterval(updateDateTime, 1000);
        updateDateTime();
    }

    function showMainApp() {
        document.getElementById('login-page').style.display = 'none';
        document.getElementById('main-app').style.display = 'flex';

        if (state.user) {
            document.getElementById('current-user').textContent = state.user.username || 'Admin';
        }

        router.navigate('dashboard');
        auth.startRefresh();
    }

    document.addEventListener('DOMContentLoaded', init);
})();
