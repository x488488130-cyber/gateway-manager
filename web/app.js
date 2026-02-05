const API_BASE = window.location.origin;

// Internationalization
const translations = {
    en: {
        app_title: 'API Gateway',
        nav_dashboard: 'Dashboard',
        nav_routes: 'Routes',
        nav_apis: 'API Management',
        nav_users: 'Users',
        nav_services: 'Services',
        nav_deployments: 'Deployments',
        nav_settings: 'Settings',
        dashboard_title: 'Global Statistics',
        stat_total: 'Total Requests',
        stat_success: 'Success (2xx)',
        stat_client_err: 'Client Errors (4xx)',
        stat_server_err: 'Server Errors (5xx)',
        chart_status_dist: 'Request Status Distribution',
        chart_traffic_trend: 'Traffic Trend',
        chart_no_data: 'Traffic history chart requires time-series data',
        routes_title: 'Route Management',
        btn_new_route: 'New Route',
        col_id: 'ID',
        col_path: 'Path',
        col_target: 'Target URL',
        col_actions: 'Actions',
        lbl_auth_type: 'Auth Type',
        lbl_valid_keys: 'Valid API Keys (comma separated)',
        lbl_jwt_secret: 'JWT Secret',
        lbl_ak: 'AK',
        lbl_sk: 'SK',
        lbl_rate_limit: 'Rate Limit (req/s)',
        lbl_burst: 'Burst',
        lbl_ip_whitelist: 'IP Whitelist (comma/CIDR)',
        lbl_ip_blacklist: 'IP Blacklist (comma/CIDR)',
        lbl_block_sql_injection: 'Block SQL Injection',
        lbl_ai_provider: 'AI Provider',
        lbl_ai_key: 'AI Key',
        col_actions: 'Actions',
        no_routes: 'No routes found.',
        apis_title: 'API Management',
        btn_new_api: 'New API',
        col_method: 'Method',
        col_api_name: 'API Name',
        no_apis: 'No APIs found.',
        modal_add_api: 'Add New API',
        modal_edit_api: 'Edit API',
        lbl_api_name: 'API Name',
        lbl_method: 'Method',
        lbl_path: 'Path',
        users_title: 'User Management',
        btn_add_user: 'Add User',
        col_username: 'Username',
        col_role: 'Role',
        col_created_at: 'Created At',
        services_title: 'Service Management',
        btn_register_service: 'Register Service',
        col_name: 'Name',
        col_desc: 'Description',
        col_status: 'Status',
        deployments_title: 'Deployment Management',
        btn_publish: 'Publish Version',
        col_version: 'Version',
        col_time: 'Time',
        settings_title: 'System Settings',
        setting_alert_config: 'Alert Configuration',
        lbl_alert_email: 'Alert Email',
        lbl_alert_threshold: 'Alert Threshold (Requests/min)',
        btn_save_email: 'Save Email',
        btn_save_threshold: 'Save Threshold',
        setting_forward_config: 'Forward Configuration',
        lbl_timeout: 'Default Timeout (ms)',
        btn_save: 'Save',
        modal_add_route: 'Add New Route',
        lbl_route_id: 'Route ID',
        hint_route_id: 'Unique identifier (e.g., user-service)',
        lbl_path_prefix: 'Path Prefix',
        lbl_target_url: 'Target URL',
        btn_cancel: 'Cancel',
        btn_create: 'Create Route',
        modal_edit_route: 'Edit Route',
        modal_add_user: 'Add New User',
        lbl_username: 'Username',
        lbl_password: 'Password',
        lbl_role: 'Role',
        btn_create_user: 'Create User',
        modal_register_service: 'Register Service',
        lbl_service_id: 'Service ID',
        lbl_service_name: 'Service Name',
        lbl_desc: 'Description',
        lbl_appid: 'AppID (Auto-generated)',
        lbl_appkey: 'AppKey (Auto-generated)',
        btn_register: 'Register',
        modal_publish: 'Publish Version',
        hint_deploy_desc: 'Describe what changed in this version...',
        warn_publish: 'Publishing will make all current Draft Routes and Services active.',
        btn_publish_now: 'Publish Now',
        btn_edit: 'Edit',
        btn_delete: 'Delete',
        status_active: 'Active',
        status_inactive: 'Inactive',
        status_enabled: 'Enabled',
        status_disabled: 'Disabled',
        btn_rollback: 'Rollback to this',
        lbl_current: 'Current',
        no_services: 'No services registered',
        no_deployments: 'No deployments found'
    },
    cn: {
        app_title: 'API 网关',
        nav_dashboard: '仪表盘',
        nav_routes: '路由管理',
        nav_users: '用户管理',
        nav_services: '服务管理',
        nav_deployments: '部署管理',
        nav_settings: '系统设置',
        dashboard_title: '全局统计',
        stat_total: '总请求数',
        stat_success: '成功 (2xx)',
        stat_client_err: '客户端错误 (4xx)',
        stat_server_err: '服务端错误 (5xx)',
        chart_status_dist: '请求状态分布',
        chart_traffic_trend: '流量趋势',
        chart_no_data: '流量历史图表需要时间序列数据',
        routes_title: '路由管理',
        btn_new_route: '新建路由',
        col_id: 'ID',
        col_path: '路径',
        col_target: '目标 URL',
        col_actions: '操作',
        lbl_auth_type: '认证类型',
        lbl_valid_keys: 'API Key 列表（逗号分隔）',
        lbl_jwt_secret: 'JWT 密钥',
        lbl_ak: 'AK',
        lbl_sk: 'SK',
        lbl_rate_limit: '限流速率 (次/秒)',
        lbl_burst: '突发量',
        lbl_ip_whitelist: 'IP 白名单（逗号/CIDR）',
        lbl_ip_blacklist: 'IP 黑名单（逗号/CIDR）',
        lbl_block_sql_injection: '阻断 SQL 注入',
        lbl_ai_provider: 'AI 供应商',
        lbl_ai_key: 'AI Key',
        col_actions: '操作',
        no_routes: '未找到路由。',
        apis_title: 'API 管理',
        btn_new_api: '新建 API',
        col_method: '方法',
        col_api_name: 'API 名称',
        no_apis: '未找到 API。',
        modal_add_api: '添加新 API',
        modal_edit_api: '编辑 API',
        lbl_api_name: 'API 名称',
        lbl_method: '方法',
        lbl_path: '路径',
        users_title: '用户管理',
        btn_add_user: '添加用户',
        col_username: '用户名',
        col_role: '角色',
        col_created_at: '创建时间',
        services_title: '服务管理',
        btn_register_service: '注册服务',
        col_name: '名称',
        col_desc: '描述',
        col_status: '状态',
        deployments_title: '部署管理',
        btn_publish: '发布版本',
        col_version: '版本',
        col_time: '时间',
        settings_title: '系统设置',
        setting_alert_config: '告警配置',
        lbl_alert_email: '告警邮箱',
        lbl_alert_threshold: '告警阈值 (请求/分)',
        btn_save_email: '保存邮箱',
        btn_save_threshold: '保存阈值',
        setting_forward_config: '转发配置',
        lbl_timeout: '默认超时 (ms)',
        btn_save: '保存',
        modal_add_route: '添加新路由',
        lbl_route_id: '路由 ID',
        hint_route_id: '唯一标识符 (例如: user-service)',
        lbl_path_prefix: '路径前缀',
        lbl_target_url: '目标 URL',
        btn_cancel: '取消',
        btn_create: '创建路由',
        modal_edit_route: '编辑路由',
        modal_add_user: '添加新用户',
        lbl_username: '用户名',
        lbl_password: '密码',
        lbl_role: '角色',
        btn_create_user: '创建用户',
        modal_register_service: '注册服务',
        lbl_service_id: '服务 ID',
        lbl_service_name: '服务名称',
        lbl_desc: '描述',
        lbl_appid: 'AppID (自动生成)',
        lbl_appkey: 'AppKey (自动生成)',
        btn_register: '注册',
        modal_publish: '发布版本',
        hint_deploy_desc: '描述此版本的变更内容...',
        warn_publish: '发布将激活当前所有草稿路由和服务。',
        btn_publish_now: '立即发布',
        btn_edit: '编辑',
        btn_delete: '删除',
        status_active: '活跃',
        status_inactive: '非活跃',
        status_enabled: '已启用',
        status_disabled: '已禁用',
        btn_rollback: '回滚到此版本',
        lbl_current: '当前版本',
        no_services: '暂无服务注册',
        no_deployments: '暂无部署记录'
    }
};

let currentLang = localStorage.getItem('lang') || 'en';

function t(key) {
    return translations[currentLang][key] || key;
}

function setLanguage(lang) {
    currentLang = lang;
    localStorage.setItem('lang', lang);
    
    const langDisplay = document.getElementById('lang-display');
    if (langDisplay) langDisplay.textContent = lang.toUpperCase();
    
    document.querySelectorAll('[data-i18n]').forEach(el => {
        const key = el.getAttribute('data-i18n');
        if (translations[lang][key]) {
            if (el.tagName === 'INPUT' || el.tagName === 'TEXTAREA') {
                el.placeholder = translations[lang][key];
            } else {
                el.textContent = translations[lang][key];
            }
        }
    });
    
    // Refresh dynamic lists to apply translations
    const activeSection = document.querySelector('nav a.active-nav');
    if (activeSection) {
        const sectionId = activeSection.id.replace('nav-', '');
        if (sectionId === 'routes') loadRoutes();
        if (sectionId === 'apis') loadAPIs();
        if (sectionId === 'users') loadUsers();
        if (sectionId === 'services') loadServices();
        if (sectionId === 'deployments') loadDeployments();
    }
}

function toggleLanguage() {
    const newLang = currentLang === 'en' ? 'cn' : 'en';
    setLanguage(newLang);
}

// Auth
const token = localStorage.getItem('auth_token');
const user = JSON.parse(localStorage.getItem('user_info') || '{}');

if (!token) {
    window.location.href = '/dashboard/login.html';
}

if (user.username) {
    const userDisplay = document.getElementById('user-display');
    if (userDisplay) userDisplay.textContent = user.username;
}

function logout() {
    localStorage.removeItem('auth_token');
    localStorage.removeItem('user_info');
    window.location.href = '/dashboard/login.html';
}

async function authFetch(url, options = {}) {
    options.headers = {
        ...options.headers,
        'Authorization': `Bearer ${token}`
    };
    
    const response = await fetch(url, options);
    
    if (response.status === 401) {
        logout();
        throw new Error('Unauthorized');
    }
    
    return response;
}

// Navigation
function showSection(sectionId) {
    // Hide all sections
    document.querySelectorAll('[id^="section-"]').forEach(el => el.classList.add('hidden'));
    // Show target section
    document.getElementById(`section-${sectionId}`).classList.remove('hidden');

    // Update nav state
    document.querySelectorAll('nav a').forEach(el => el.classList.remove('active-nav'));
    document.getElementById(`nav-${sectionId}`).classList.add('active-nav');

    // Load data
    if (sectionId === 'routes') loadRoutes();
    if (sectionId === 'dashboard') fetchStats();
    if (sectionId === 'users') loadUsers();
    if (sectionId === 'services') loadServices();
    if (sectionId === 'deployments') loadDeployments();
    if (sectionId === 'settings') loadSettings();
}

// Stats & Charts
let statusChart = null;

async function fetchStats() {
    try {
        const response = await authFetch(`${API_BASE}/stats`);
        if (!response.ok) throw new Error('Failed to fetch stats');
        const stats = await response.json();
        
        // Update counters
        document.getElementById('stat-total').textContent = stats.total_requests;
        document.getElementById('stat-2xx').textContent = stats.status_2xx;
        document.getElementById('stat-4xx').textContent = stats.status_4xx;
        document.getElementById('stat-5xx').textContent = stats.status_5xx;

        // Update Chart
        updateChart(stats);
    } catch (error) {
        console.error('Error fetching stats:', error);
        showToast('Failed to load stats', true);
    }
}

function updateChart(stats) {
    const ctx = document.getElementById('statusChart').getContext('2d');
    
    if (statusChart) {
        statusChart.destroy();
    }

    statusChart = new Chart(ctx, {
        type: 'doughnut',
        data: {
            labels: ['Success (2xx)', 'Client Error (4xx)', 'Server Error (5xx)'],
            datasets: [{
                data: [stats.status_2xx, stats.status_4xx, stats.status_5xx],
                backgroundColor: ['#10B981', '#F59E0B', '#EF4444'],
                hoverOffset: 4
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    position: 'right',
                }
            }
        }
    });
}

// Routes Management
async function loadRoutes() {
    try {
        const response = await authFetch(`${API_BASE}/routes`);
        const routes = await response.json();
        const tbody = document.getElementById('route-table-body');
        const emptyState = document.getElementById('empty-state');
        
        tbody.innerHTML = '';
        
        if (!routes || routes.length === 0) {
            emptyState.classList.remove('hidden');
            return;
        }
        
        emptyState.classList.add('hidden');
        routes.forEach(route => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">${route.id}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">${route.path}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">${route.target_url}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    ${route.auth_type || 'none'} / RL:${route.rate_limit || 0}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <button onclick="editRoute('${route.id}')" class="text-indigo-600 hover:text-indigo-900 mr-4">${t('btn_edit')}</button>
                    <button onclick="deleteRoute('${route.id}')" class="text-red-600 hover:text-red-900">${t('btn_delete')}</button>
                </td>
            `;
            tbody.appendChild(tr);
        });
    } catch (error) {
        console.error('Error loading routes:', error);
        showToast('Failed to load routes', true);
    }
}

function openAddModal() {
    document.getElementById('add-modal').classList.remove('hidden');
}

// Form Submission - Add Route
document.getElementById('add-route-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());
    data.rate_limit = parseFloat(data.rate_limit || '0') || 0;
    data.burst = parseInt(data.burst || '0') || 0;
    data.block_sql_injection = !!data.block_sql_injection;
    data.valid_keys = splitCSV(data.valid_keys);
    data.ip_whitelist = splitCSV(data.ip_whitelist);
    data.ip_blacklist = splitCSV(data.ip_blacklist);
    try {
        const response = await authFetch(`${API_BASE}/routes`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        
        if (!response.ok) {
            const err = await response.text();
            throw new Error(err);
        }
        
        document.getElementById('add-modal').classList.add('hidden');
        e.target.reset();
        loadRoutes();
        showToast('Route created successfully');
    } catch (error) {
        showToast(error.message, true);
    }
});

// Delete Route
async function deleteRoute(id) {
    if (!confirm('Are you sure you want to delete this route?')) return;
    
    try {
        const response = await authFetch(`${API_BASE}/routes/${id}`, {
            method: 'DELETE'
        });
        
        if (!response.ok) throw new Error('Failed to delete route');
        
        loadRoutes();
        showToast('Route deleted successfully');
    } catch (error) {
        showToast(error.message, true);
    }
}

// Edit Route
async function editRoute(id) {
    try {
        const response = await authFetch(`${API_BASE}/routes`);
        const routes = await response.json();
        const route = routes.find(r => r.id === id);
        
        if (!route) return;

        document.getElementById('edit-route-id').value = route.id;
        document.querySelector('#edit-route-form [name="path"]').value = route.path;
        document.querySelector('#edit-route-form [name="target_url"]').value = route.target_url;
        document.getElementById('edit-auth-type').value = route.auth_type || 'none';
        document.getElementById('edit-valid-keys').value = (route.valid_keys || []).join(',');
        document.getElementById('edit-jwt-secret').value = route.jwt_secret || '';
        document.getElementById('edit-ak').value = route.ak || '';
        document.getElementById('edit-sk').value = route.sk || '';
        document.getElementById('edit-rate-limit').value = route.rate_limit || 0;
        document.getElementById('edit-burst').value = route.burst || 0;
        document.getElementById('edit-ip-whitelist').value = (route.ip_whitelist || []).join(',');
        document.getElementById('edit-ip-blacklist').value = (route.ip_blacklist || []).join(',');
        document.getElementById('edit-block-sql').checked = !!route.block_sql_injection;
        document.getElementById('edit-ai-provider').value = route.ai_provider || '';
        document.getElementById('edit-ai-key').value = route.ai_key || '';
        
        document.getElementById('edit-modal').classList.remove('hidden');
    } catch (error) {
        showToast('Failed to load route details', true);
    }
}

function splitCSV(str) {
    if (!str) return [];
    return str.split(',').map(s => s.trim()).filter(Boolean);
}

document.getElementById('edit-route-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const id = document.getElementById('edit-route-id').value;
    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());
    data.id = id;
    data.rate_limit = parseFloat(data.rate_limit || '0') || 0;
    data.burst = parseInt(data.burst || '0') || 0;
    data.block_sql_injection = !!data.block_sql_injection;
    data.valid_keys = splitCSV(data.valid_keys);
    data.ip_whitelist = splitCSV(data.ip_whitelist);
    data.ip_blacklist = splitCSV(data.ip_blacklist);

    try {
        const response = await authFetch(`${API_BASE}/routes/${id}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });

        if (!response.ok) throw new Error('Failed to update route');

        document.getElementById('edit-modal').classList.add('hidden');
        loadRoutes();
        showToast('Route updated successfully');
    } catch (error) {
        showToast(error.message, true);
    }
});

// User Management
async function loadUsers() {
    try {
        const response = await authFetch(`${API_BASE}/users`);
        const users = await response.json();
        const tbody = document.getElementById('users-table-body');
        
        tbody.innerHTML = '';
        
        users.forEach(u => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">${u.id}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">${u.username}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    <span class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full ${u.role === 'admin' ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'}">
                        ${u.role}
                    </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">${new Date(u.created_at).toLocaleString()}</td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    ${u.username !== 'admin' && u.id !== user.id ? 
                        `<button onclick="deleteUser('${u.id}')" class="text-red-600 hover:text-red-900">${t('btn_delete')}</button>` : 
                        `<span class="text-gray-400 cursor-not-allowed">${t('btn_delete')}</span>`}
                </td>
            `;
            tbody.appendChild(tr);
        });
    } catch (error) {
        console.error('Error loading users:', error);
        showToast('Failed to load users', true);
    }
}

function openUserModal() {
    document.getElementById('user-modal').classList.remove('hidden');
}

document.getElementById('add-user-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());
    
    try {
        const response = await authFetch(`${API_BASE}/users`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        
        if (!response.ok) {
            const err = await response.text();
            throw new Error(err);
        }
        
        document.getElementById('user-modal').classList.add('hidden');
        e.target.reset();
        loadUsers();
        showToast('User created successfully');
    } catch (error) {
        showToast(error.message, true);
    }
});

async function deleteUser(id) {
    if (!confirm('Are you sure you want to delete this user?')) return;
    
    try {
        const response = await authFetch(`${API_BASE}/users/${id}`, {
            method: 'DELETE'
        });
        
        if (!response.ok) throw new Error('Failed to delete user');
        
        loadUsers();
        showToast('User deleted successfully');
    } catch (error) {
        showToast(error.message, true);
    }
}

// Service Management
async function loadServices() {
    try {
        const response = await authFetch(`${API_BASE}/services`);
        const services = await response.json();
        const tbody = document.getElementById('services-table-body');
        
        tbody.innerHTML = '';
        
        if (!services || services.length === 0) {
            tbody.innerHTML = `<tr><td colspan="5" class="px-6 py-4 text-center text-gray-500">${t('no_services')}</td></tr>`;
            return;
        }

        services.forEach(s => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">${s.name}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm font-mono text-gray-500">${s.app_id}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">${s.description}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    <span class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full ${s.status === 'enabled' ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'}">
                        ${s.status === 'enabled' ? t('status_enabled') : t('status_disabled')}
                    </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <button onclick="deleteService('${s.id}')" class="text-red-600 hover:text-red-900">${t('btn_delete')}</button>
                </td>
            `;
            tbody.appendChild(tr);
        });
    } catch (error) {
        console.error('Error loading services:', error);
        showToast('Failed to load services', true);
    }
}

function generateAppCredentials() {
    const appId = 'app_' + Math.random().toString(36).substr(2, 8);
    const appKey = Math.random().toString(36).substr(2, 12) + Math.random().toString(36).substr(2, 12);
    document.getElementById('service-appid').value = appId;
    document.getElementById('service-appkey').value = appKey;
}

// API Management
async function loadAPIs() {
    try {
        const response = await authFetch(`${API_BASE}/apis`);
        const apis = await response.json();
        const tbody = document.getElementById('api-table-body');
        const emptyState = document.getElementById('api-empty-state');
        
        tbody.innerHTML = '';
        
        if (!apis || apis.length === 0) {
            emptyState.classList.remove('hidden');
            return;
        }
        
        emptyState.classList.add('hidden');
        apis.forEach(api => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">${api.name}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    <span class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full bg-blue-100 text-blue-800">
                        ${api.method}
                    </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">${api.path}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    <span class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full ${api.status === 'enabled' ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'}">
                        ${api.status === 'enabled' ? t('status_enabled') : t('status_disabled')}
                    </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    <button onclick="editAPI('${api.id}')" class="text-indigo-600 hover:text-indigo-900 mr-4">${t('btn_edit')}</button>
                    <button onclick="deleteAPI('${api.id}')" class="text-red-600 hover:text-red-900">${t('btn_delete')}</button>
                </td>
            `;
            tbody.appendChild(tr);
        });
    } catch (error) {
        console.error('Error loading APIs:', error);
        showToast('Failed to load APIs', true);
    }
}

document.getElementById('api-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const id = document.getElementById('api-id').value;
    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());
    data.id = id;

    const method = id ? 'PUT' : 'POST';
    const url = id ? `${API_BASE}/apis/${id}` : `${API_BASE}/apis`;

    try {
        const response = await authFetch(url, {
            method: method,
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });

        if (!response.ok) {
            const err = await response.text();
            throw new Error(err);
        }

        document.getElementById('api-modal').classList.add('hidden');
        e.target.reset();
        loadAPIs();
        showToast(id ? 'API updated successfully' : 'API created successfully');
    } catch (error) {
        showToast(error.message, true);
    }
});

async function editAPI(id) {
    try {
        const response = await authFetch(`${API_BASE}/apis`);
        const apis = await response.json();
        const api = apis.find(a => a.id === id);
        
        if (!api) return;

        document.getElementById('api-id').value = api.id;
        document.querySelector('#api-form [name="name"]').value = api.name;
        document.querySelector('#api-form [name="method"]').value = api.method;
        document.querySelector('#api-form [name="path"]').value = api.path;
        document.querySelector('#api-form [name="description"]').value = api.description;
        document.querySelector('#api-form [name="status"]').value = api.status;
        
        document.getElementById('api-modal-title').textContent = t('modal_edit_api');
        document.getElementById('api-modal').classList.remove('hidden');
    } catch (error) {
        showToast('Failed to load API details', true);
    }
}

async function deleteAPI(id) {
    if (!confirm('Are you sure you want to delete this API?')) return;
    
    try {
        const response = await authFetch(`${API_BASE}/apis/${id}`, {
            method: 'DELETE'
        });
        
        if (!response.ok) throw new Error('Failed to delete API');
        
        loadAPIs();
        showToast('API deleted successfully');
    } catch (error) {
        showToast(error.message, true);
    }
}

document.getElementById('add-service-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());
    
    try {
        const response = await authFetch(`${API_BASE}/services`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        
        if (!response.ok) {
            const err = await response.text();
            throw new Error(err);
        }
        
        document.getElementById('service-modal').classList.add('hidden');
        e.target.reset();
        generateAppCredentials(); // Reset for next use
        loadServices();
        showToast('Service registered successfully');
    } catch (error) {
        showToast(error.message, true);
    }
});

async function deleteService(id) {
    if (!confirm('Are you sure you want to delete this service?')) return;
    
    try {
        const response = await authFetch(`${API_BASE}/services/${id}`, {
            method: 'DELETE'
        });
        
        if (!response.ok) throw new Error('Failed to delete service');
        
        loadServices();
        showToast('Service deleted successfully');
    } catch (error) {
        showToast(error.message, true);
    }
}

// Deployment Management
async function loadDeployments() {
    try {
        const response = await authFetch(`${API_BASE}/deployments`);
        const deployments = await response.json();
        const tbody = document.getElementById('deployments-table-body');
        
        tbody.innerHTML = '';
        
        // Sort by CreatedAt descending (newest first)
        deployments.sort((a, b) => new Date(b.created_at) - new Date(a.created_at));

        if (!deployments || deployments.length === 0) {
             tbody.innerHTML = `<tr><td colspan="5" class="px-6 py-4 text-center text-gray-500">${t('no_deployments')}</td></tr>`;
            return;
        }

        deployments.forEach(d => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">v${d.version}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">${d.description}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">${new Date(d.created_at).toLocaleString()}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    <span class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full ${d.is_active ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'}">
                        ${d.is_active ? t('status_active') : t('status_inactive')}
                    </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                    ${!d.is_active ? 
                        `<button onclick="rollbackDeployment('${d.id}')" class="text-indigo-600 hover:text-indigo-900">${t('btn_rollback')}</button>` : 
                        `<span class="text-gray-400">${t('lbl_current')}</span>`}
                </td>
            `;
            tbody.appendChild(tr);
        });
    } catch (error) {
        console.error('Error loading deployments:', error);
        showToast('Failed to load deployments', true);
    }
}

document.getElementById('deployment-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());
    
    try {
        const response = await authFetch(`${API_BASE}/deployments`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        
        if (!response.ok) {
            const err = await response.text();
            throw new Error(err);
        }
        
        document.getElementById('deployment-modal').classList.add('hidden');
        e.target.reset();
        loadDeployments();
        showToast('Deployment published successfully');
    } catch (error) {
        showToast(error.message, true);
    }
});

async function rollbackDeployment(id) {
    if (!confirm('Are you sure you want to rollback to this version? Current draft changes might be lost if not saved.')) return;
    
    try {
        const response = await authFetch(`${API_BASE}/deployments/${id}/rollback`, {
            method: 'POST'
        });
        
        if (!response.ok) throw new Error('Failed to rollback');
        
        loadDeployments();
        showToast('Rollback successful');
    } catch (error) {
        showToast(error.message, true);
    }
}

// System Settings
async function loadSettings() {
    try {
        const response = await authFetch(`${API_BASE}/settings`);
        const settings = await response.json();
        
        // Populate fields if they exist
        const timeout = settings.find(s => s.key === 'timeout');
        if (timeout) document.getElementById('setting-timeout').value = timeout.value;

        const email = settings.find(s => s.key === 'alert-email');
        if (email) document.getElementById('setting-alert-email').value = email.value;

        const threshold = settings.find(s => s.key === 'alert-threshold');
        if (threshold) document.getElementById('setting-alert-threshold').value = threshold.value;

    } catch (error) {
        console.error('Error loading settings:', error);
        showToast('Failed to load settings', true);
    }
}

async function saveSetting(key, value) {
    try {
        const response = await authFetch(`${API_BASE}/settings`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ key, value })
        });
        
        if (!response.ok) throw new Error('Failed to save setting');
        
        showToast('Setting saved');
    } catch (error) {
        showToast(error.message, true);
    }
}

// Toast Notification
function showToast(message, isError = false) {
    const toast = document.createElement('div');
    toast.className = `fixed bottom-4 right-4 px-6 py-3 rounded-lg shadow-lg text-white transform transition-all duration-300 translate-y-full ${isError ? 'bg-red-500' : 'bg-green-500'}`;
    toast.textContent = message;
    document.body.appendChild(toast);

    // Animate in
    setTimeout(() => toast.classList.remove('translate-y-full'), 10);

    // Remove after 3s
    setTimeout(() => {
        toast.classList.add('translate-y-full');
        setTimeout(() => toast.remove(), 300);
    }, 3000);
}

// Initial Load
document.addEventListener('DOMContentLoaded', () => {
    setLanguage(currentLang);
    fetchStats();
    generateAppCredentials();
});
