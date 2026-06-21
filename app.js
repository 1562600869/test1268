const API_BASE = '/api';

async function apiFetch(url, options = {}) {
    const response = await fetch(`${API_BASE}${url}`, {
        headers: {
            'Content-Type': 'application/json',
            ...options.headers
        },
        ...options
    });
    if (!response.ok) {
        const err = await response.json().catch(() => ({ error: '请求失败' }));
        throw new Error(err.error || '请求失败');
    }
    return response.status !== 204 ? response.json() : null;
}

function formatTime(sec) {
    if (!sec || sec === 0) return '-';
    sec = Math.round(sec);
    const h = Math.floor(sec / 3600);
    const m = Math.floor((sec % 3600) / 60);
    const s = sec % 60;
    if (h > 0) return `${h}h${m}m${s}s`;
    if (m > 0) return `${m}m${s}s`;
    return `${s}s`;
}

function getStatusClass(status) {
    switch(status) {
        case '训练中': return 'status-training';
        case '休息': return 'status-rest';
        case '退营': return 'status-quit';
        default: return '';
    }
}

document.querySelectorAll('.tab-btn').forEach(btn => {
    btn.addEventListener('click', () => {
        document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
        document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
        btn.classList.add('active');
        document.getElementById(btn.dataset.tab).classList.add('active');
    });
});

async function loadCampers() {
    try {
        const campers = await apiFetch('/campers');
        const tbody = document.querySelector('#campersTable tbody');
        tbody.innerHTML = campers.map(c => `
            <tr>
                <td>${c.id}</td>
                <td>${c.nickname}</td>
                <td>${c.phone}</td>
                <td>${c.target_race}</td>
                <td>${c.best_time_sec} (${formatTime(c.best_time_sec)})</td>
                <td><span class="status-badge ${getStatusClass(c.status)}">${c.status}</span></td>
                <td>
                    <button class="btn-edit" onclick="editCamper(${c.id})">编辑</button>
                    <button class="btn-delete" onclick="deleteCamper(${c.id})">删除</button>
                </td>
            </tr>
        `).join('');
        loadCamperSelects();
    } catch (err) {
        alert(err.message);
    }
}

document.getElementById('camperForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
        const camper = {
            nickname: document.getElementById('camperNickname').value,
            phone: document.getElementById('camperPhone').value,
            target_race: document.getElementById('camperRace').value,
            best_time_sec: parseInt(document.getElementById('camperBestTime').value),
            status: document.getElementById('camperStatus').value
        };
        await apiFetch('/campers', {
            method: 'POST',
            body: JSON.stringify(camper)
        });
        e.target.reset();
        loadCampers();
        alert('添加成功');
    } catch (err) {
        alert(err.message);
    }
});

async function editCamper(id) {
    const campers = await apiFetch('/campers');
    const camper = campers.find(c => c.id === id);
    if (!camper) return;

    const modal = document.getElementById('editModal');
    const body = document.getElementById('modalBody');
    body.innerHTML = `
        <form id="editCamperForm">
            <input type="text" id="editNickname" value="${camper.nickname}" placeholder="昵称" required>
            <input type="text" id="editPhone" value="${camper.phone}" placeholder="手机" required>
            <select id="editRace" required>
                <option value="5K" ${camper.target_race === '5K' ? 'selected' : ''}>5K</option>
                <option value="10K" ${camper.target_race === '10K' ? 'selected' : ''}>10K</option>
                <option value="半马" ${camper.target_race === '半马' ? 'selected' : ''}>半马</option>
                <option value="全马" ${camper.target_race === '全马' ? 'selected' : ''}>全马</option>
            </select>
            <input type="number" id="editBestTime" value="${camper.best_time_sec}" placeholder="最佳成绩(秒)" min="1" required>
            <select id="editStatus">
                <option value="训练中" ${camper.status === '训练中' ? 'selected' : ''}>训练中</option>
                <option value="休息" ${camper.status === '休息' ? 'selected' : ''}>休息</option>
                <option value="退营" ${camper.status === '退营' ? 'selected' : ''}>退营</option>
            </select>
            <button type="submit" class="btn-primary">保存</button>
        </form>
    `;
    modal.style.display = 'block';

    document.getElementById('editCamperForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        try {
            const updated = {
                id: id,
                nickname: document.getElementById('editNickname').value,
                phone: document.getElementById('editPhone').value,
                target_race: document.getElementById('editRace').value,
                best_time_sec: parseInt(document.getElementById('editBestTime').value),
                status: document.getElementById('editStatus').value
            };
            await apiFetch(`/campers/${id}`, {
                method: 'PUT',
                body: JSON.stringify(updated)
            });
            modal.style.display = 'none';
            loadCampers();
            alert('更新成功');
        } catch (err) {
            alert(err.message);
        }
    });
}

async function deleteCamper(id) {
    if (!confirm('确定删除该营员吗？')) return;
    try {
        await apiFetch(`/campers/${id}`, { method: 'DELETE' });
        loadCampers();
        alert('删除成功');
    } catch (err) {
        alert(err.message);
    }
}

async function loadPlans() {
    try {
        const plans = await apiFetch('/plans');
        const tbody = document.querySelector('#plansTable tbody');
        tbody.innerHTML = plans.map(p => `
            <tr>
                <td>${p.id}</td>
                <td>${p.name}</td>
                <td>${p.type}</td>
                <td>${p.distance_km}</td>
                <td>${p.plan_date}</td>
                <td>
                    <button class="btn-edit" onclick="editPlan(${p.id})">编辑</button>
                    <button class="btn-delete" onclick="deletePlan(${p.id})">删除</button>
                </td>
            </tr>
        `).join('');
        loadPlanSelects();
    } catch (err) {
        alert(err.message);
    }
}

document.getElementById('planForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
        const plan = {
            name: document.getElementById('planName').value,
            type: document.getElementById('planType').value,
            distance_km: parseInt(document.getElementById('planDistance').value),
            plan_date: document.getElementById('planDate').value
        };
        await apiFetch('/plans', {
            method: 'POST',
            body: JSON.stringify(plan)
        });
        e.target.reset();
        loadPlans();
        alert('添加成功');
    } catch (err) {
        alert(err.message);
    }
});

async function editPlan(id) {
    const plans = await apiFetch('/plans');
    const plan = plans.find(p => p.id === id);
    if (!plan) return;

    const modal = document.getElementById('editModal');
    const body = document.getElementById('modalBody');
    body.innerHTML = `
        <form id="editPlanForm">
            <input type="text" id="editPlanName" value="${plan.name}" placeholder="计划名" required>
            <select id="editPlanType" required>
                <option value="有氧慢跑" ${plan.type === '有氧慢跑' ? 'selected' : ''}>有氧慢跑</option>
                <option value="节奏跑" ${plan.type === '节奏跑' ? 'selected' : ''}>节奏跑</option>
                <option value="间歇跑" ${plan.type === '间歇跑' ? 'selected' : ''}>间歇跑</option>
                <option value="长距离" ${plan.type === '长距离' ? 'selected' : ''}>长距离</option>
                <option value="恢复跑" ${plan.type === '恢复跑' ? 'selected' : ''}>恢复跑</option>
            </select>
            <input type="number" id="editPlanDistance" value="${plan.distance_km}" placeholder="距离(km)" min="1" required>
            <input type="date" id="editPlanDate" value="${plan.plan_date}" required>
            <button type="submit" class="btn-primary">保存</button>
        </form>
    `;
    modal.style.display = 'block';

    document.getElementById('editPlanForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        try {
            const updated = {
                id: id,
                name: document.getElementById('editPlanName').value,
                type: document.getElementById('editPlanType').value,
                distance_km: parseInt(document.getElementById('editPlanDistance').value),
                plan_date: document.getElementById('editPlanDate').value
            };
            await apiFetch(`/plans/${id}`, {
                method: 'PUT',
                body: JSON.stringify(updated)
            });
            modal.style.display = 'none';
            loadPlans();
            alert('更新成功');
        } catch (err) {
            alert(err.message);
        }
    });
}

async function deletePlan(id) {
    if (!confirm('确定删除该训练计划吗？')) return;
    try {
        await apiFetch(`/plans/${id}`, { method: 'DELETE' });
        loadPlans();
        alert('删除成功');
    } catch (err) {
        alert(err.message);
    }
}

async function loadRecords() {
    try {
        const records = await apiFetch('/records');
        const tbody = document.querySelector('#recordsTable tbody');
        tbody.innerHTML = records.map(r => {
            const pace = r.actual_distance > 0 ? (r.time_sec / r.actual_distance).toFixed(2) : '-';
            return `
                <tr>
                    <td>${r.id}</td>
                    <td>${r.camper_id}</td>
                    <td>${r.plan_id}</td>
                    <td>${r.actual_distance}</td>
                    <td>${r.time_sec} (${formatTime(r.time_sec)})</td>
                    <td>${r.heart_rate}</td>
                    <td>${pace}</td>
                    <td>${r.created_at}</td>
                </tr>
            `;
        }).join('');
    } catch (err) {
        alert(err.message);
    }
}

async function loadCamperSelects() {
    try {
        const campers = await apiFetch('/campers');
        const options = campers
            .filter(c => c.status === '训练中')
            .map(c => `<option value="${c.id}">${c.id} - ${c.nickname}</option>`)
            .join('');
        document.getElementById('recordCamper').innerHTML = '<option value="">选择营员</option>' + options;

        const allOptions = campers.map(c => `<option value="${c.id}">${c.id} - ${c.nickname}</option>`).join('');
        document.getElementById('statsCamperSelect').innerHTML = '<option value="">选择营员</option>' + allOptions;
    } catch (err) {
        console.error(err);
    }
}

async function loadPlanSelects() {
    try {
        const plans = await apiFetch('/plans');
        const options = plans.map(p => `<option value="${p.id}">${p.id} - ${p.name} (${p.type})</option>`).join('');
        document.getElementById('recordPlan').innerHTML = '<option value="">选择计划</option>' + options;
        document.getElementById('statsPlanSelect').innerHTML = '<option value="">选择计划</option>' + options;
    } catch (err) {
        console.error(err);
    }
}

document.getElementById('recordForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    try {
        const record = {
            camper_id: parseInt(document.getElementById('recordCamper').value),
            plan_id: parseInt(document.getElementById('recordPlan').value),
            actual_distance: parseInt(document.getElementById('recordDistance').value),
            time_sec: parseInt(document.getElementById('recordTime').value),
            heart_rate: parseInt(document.getElementById('recordHeartRate').value)
        };
        await apiFetch('/records', {
            method: 'POST',
            body: JSON.stringify(record)
        });
        e.target.reset();
        loadRecords();
        alert('提交成功');
    } catch (err) {
        alert(err.message);
    }
});

document.getElementById('queryCamperStats').addEventListener('click', async () => {
    const camperId = document.getElementById('statsCamperSelect').value;
    if (!camperId) {
        alert('请选择营员');
        return;
    }
    try {
        const stats = await apiFetch(`/camper-stats?camper_id=${camperId}`);
        document.getElementById('camperStatsResult').innerHTML = `
            <div class="stats-grid">
                <div class="stat-item">
                    <span class="stat-label">营员</span>
                    <span class="stat-value">${stats.nickname}</span>
                </div>
                <div class="stat-item">
                    <span class="stat-label">本月训练次数</span>
                    <span class="stat-value">${stats.training_count} 次</span>
                </div>
                <div class="stat-item">
                    <span class="stat-label">累计距离</span>
                    <span class="stat-value">${stats.total_distance} km</span>
                </div>
            </div>
        `;
    } catch (err) {
        alert(err.message);
    }
});

document.getElementById('queryTypeStats').addEventListener('click', async () => {
    try {
        const stats = await apiFetch('/type-stats');
        const tbody = document.querySelector('#typeStatsTable tbody');
        if (stats.length === 0) {
            tbody.innerHTML = '<tr><td colspan="3" style="text-align:center;">本月暂无数据</td></tr>';
            return;
        }
        tbody.innerHTML = stats.map(s => `
            <tr>
                <td>${s.type}</td>
                <td>${s.count}</td>
                <td>${s.avg_pace_sec_per_km.toFixed(2)} (${formatTime(s.avg_pace_sec_per_km)}/km)</td>
            </tr>
        `).join('');
    } catch (err) {
        alert(err.message);
    }
});

document.getElementById('queryPlanStats').addEventListener('click', async () => {
    const planId = document.getElementById('statsPlanSelect').value;
    if (!planId) {
        alert('请选择训练计划');
        return;
    }
    try {
        const stats = await apiFetch(`/plan-stats?plan_id=${planId}`);
        document.getElementById('planStatsResult').innerHTML = `
            <div class="stats-grid">
                <div class="stat-item">
                    <span class="stat-label">计划名</span>
                    <span class="stat-value">${stats.plan_name}</span>
                </div>
                <div class="stat-item">
                    <span class="stat-label">完成人数</span>
                    <span class="stat-value">${stats.complete_count} 人</span>
                </div>
                <div class="stat-item">
                    <span class="stat-label">平均完成时间</span>
                    <span class="stat-value">${stats.avg_time_sec.toFixed(2)} 秒 (${formatTime(stats.avg_time_sec)})</span>
                </div>
            </div>
        `;
    } catch (err) {
        alert(err.message);
    }
});

document.querySelector('.close').addEventListener('click', () => {
    document.getElementById('editModal').style.display = 'none';
});

window.addEventListener('click', (e) => {
    const modal = document.getElementById('editModal');
    if (e.target === modal) {
        modal.style.display = 'none';
    }
});

document.getElementById('planDate').valueAsDate = new Date();

loadCampers();
loadPlans();
loadRecords();
