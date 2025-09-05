package dashboard

import (
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
)

// DashboardHandler manipula as requisições do dashboard
type DashboardHandler struct{}

// NewDashboardHandler cria um novo handler do dashboard
func NewDashboardHandler() *DashboardHandler {
	return &DashboardHandler{}
}

// ServeDashboard serve a página do dashboard
func (h *DashboardHandler) ServeDashboard(w http.ResponseWriter, r *http.Request) {
	// Template HTML simples para evitar problemas de parsing
	tmpl := `
<!DOCTYPE html>
<html lang="pt-BR">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go-Tasker Dashboard</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', sans-serif; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); min-height: 100vh; color: #333; }
        .container { max-width: 1400px; margin: 0 auto; padding: 20px; }
        .header { text-align: center; margin-bottom: 30px; color: white; }
        .header h1 { font-size: 2.5rem; margin-bottom: 10px; text-shadow: 2px 2px 4px rgba(0,0,0,0.3); }
        .header p { font-size: 1.1rem; opacity: 0.9; }
        .stats-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 20px; margin-bottom: 30px; }
        .stat-card { background: white; border-radius: 15px; padding: 25px; box-shadow: 0 10px 30px rgba(0,0,0,0.1); transition: transform 0.3s ease; }
        .stat-card:hover { transform: translateY(-5px); }
        .stat-card h3 { color: #667eea; margin-bottom: 15px; font-size: 1.1rem; text-transform: uppercase; letter-spacing: 1px; }
        .stat-value { font-size: 2.5rem; font-weight: bold; color: #333; margin-bottom: 10px; }
        .stat-label { color: #666; font-size: 0.9rem; }
        .progress-bar { width: 100%; height: 8px; background: #e0e0e0; border-radius: 4px; overflow: hidden; margin-top: 10px; }
        .progress-fill { height: 100%; background: linear-gradient(90deg, #667eea, #764ba2); transition: width 0.3s ease; }
        .charts-section { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-bottom: 30px; }
        .chart-card { background: white; border-radius: 15px; padding: 25px; box-shadow: 0 10px 30px rgba(0,0,0,0.1); }
        .chart-card h3 { color: #667eea; margin-bottom: 20px; text-align: center; }
        .chart-container { height: 300px; position: relative; }
        .tasks-section { background: white; border-radius: 15px; padding: 25px; box-shadow: 0 10px 30px rgba(0,0,0,0.1); margin-bottom: 30px; }
        .tasks-section h3 { color: #667eea; margin-bottom: 20px; }
        .tasks-table { width: 100%; border-collapse: collapse; }
        .tasks-table th, .tasks-table td { padding: 12px; text-align: left; border-bottom: 1px solid #eee; }
        .tasks-table th { background: #f8f9fa; font-weight: 600; color: #667eea; }
        .status-badge { padding: 4px 12px; border-radius: 20px; font-size: 0.8rem; font-weight: 600; text-transform: uppercase; }
        .status-pending { background: #fff3cd; color: #856404; }
        .status-running { background: #d1ecf1; color: #0c5460; }
        .status-completed { background: #d4edda; color: #155724; }
        .status-failed { background: #f8d7da; color: #721c24; }
        .status-timeout { background: #f5c6cb; color: #721c24; }
        .refresh-info { text-align: center; color: white; margin-top: 20px; opacity: 0.8; }
        .loading { text-align: center; padding: 40px; color: #666; }
        .error { background: #f8d7da; color: #721c24; padding: 15px; border-radius: 8px; margin: 20px 0; text-align: center; }
        @media (max-width: 768px) { .charts-section { grid-template-columns: 1fr; } .stats-grid { grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); } .header h1 { font-size: 2rem; } }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🚀 Go-Tasker Dashboard</h1>
            <p>Monitoramento em tempo real do sistema de processamento de tarefas</p>
        </div>

        <div id="loading" class="loading">
            <h3>Carregando métricas...</h3>
        </div>

        <div id="error" class="error" style="display: none;"></div>

        <div id="dashboard" style="display: none;">
            <div class="stats-grid">
                <div class="stat-card">
                    <h3>📊 Fila</h3>
                    <div class="stat-value" id="queue-size">-</div>
                    <div class="stat-label">Tarefas na fila</div>
                    <div class="progress-bar">
                        <div class="progress-fill" id="queue-progress" style="width: 0%"></div>
                    </div>
                    <div class="stat-label" id="queue-utilization">0% utilização</div>
                </div>

                <div class="stat-card">
                    <h3>⚡ Workers</h3>
                    <div class="stat-value" id="active-workers">-</div>
                    <div class="stat-label">Workers ativos</div>
                    <div class="progress-bar">
                        <div class="progress-fill" id="worker-progress" style="width: 0%"></div>
                    </div>
                    <div class="stat-label" id="worker-utilization">0% utilização</div>
                </div>

                <div class="stat-card">
                    <h3>📈 Throughput</h3>
                    <div class="stat-value" id="throughput">-</div>
                    <div class="stat-label">Tarefas/segundo</div>
                </div>

                <div class="stat-card">
                    <h3>✅ Taxa de Sucesso</h3>
                    <div class="stat-value" id="success-rate">-</div>
                    <div class="stat-label">Tarefas concluídas</div>
                </div>

                <div class="stat-card">
                    <h3>⏱️ Duração Média</h3>
                    <div class="stat-value" id="avg-duration">-</div>
                    <div class="stat-label">Segundos por tarefa</div>
                </div>

                <div class="stat-card">
                    <h3>🔄 Total Processado</h3>
                    <div class="stat-value" id="total-processed">-</div>
                    <div class="stat-label">Tarefas processadas</div>
                </div>
            </div>

            <div class="charts-section">
                <div class="chart-card">
                    <h3>📊 Status das Tarefas</h3>
                    <div class="chart-container">
                        <canvas id="tasks-chart"></canvas>
                    </div>
                </div>

                <div class="chart-card">
                    <h3>📈 Histórico de Throughput</h3>
                    <div class="chart-container">
                        <canvas id="throughput-chart"></canvas>
                    </div>
                </div>
            </div>

            <div class="tasks-section">
                <h3>📋 Tarefas Recentes</h3>
                <table class="tasks-table">
                    <thead>
                        <tr>
                            <th>ID</th>
                            <th>Status</th>
                            <th>Progresso</th>
                            <th>Criada</th>
                            <th>Duração</th>
                        </tr>
                    </thead>
                    <tbody id="tasks-tbody"></tbody>
                </table>
            </div>

            <div class="refresh-info">
                <p>🔄 Atualizações automáticas a cada 2 segundos</p>
                <p>Última atualização: <span id="last-update">-</span></p>
            </div>
        </div>
    </div>

    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <script>
        // Variáveis globais
        let tasksChart = null;
        let throughputChart = null;
        let lastMetrics = null;
        let updateInterval = null;

        // Função segura para obter elementos do DOM
        function safeGetElement(id) {
            const element = document.getElementById(id);
            if (!element) {
                console.warn('Elemento não encontrado:', id);
            }
            return element;
        }

        // Função segura para atualizar texto
        function safeUpdateText(id, text) {
            const element = safeGetElement(id);
            if (element) {
                element.textContent = text;
            }
        }

        // Função segura para atualizar barra de progresso
        function safeUpdateProgressBar(id, percentage) {
            const element = safeGetElement(id);
            if (element) {
                element.style.width = Math.min(Math.max(percentage, 0), 100) + '%';
            }
        }

        // Inicialização
        document.addEventListener('DOMContentLoaded', function() {
            try {
                console.log('Inicializando dashboard...');
                initializeCharts();
                loadMetrics();
                startPeriodicUpdates();
            } catch (error) {
                console.error('Erro na inicialização:', error);
                showError('Erro na inicialização: ' + error.message);
            }
        });

        // Inicializa os gráficos
        function initializeCharts() {
            try {
                // Gráfico de status das tarefas
                const tasksCanvas = safeGetElement('tasks-chart');
                if (tasksCanvas) {
                    const tasksCtx = tasksCanvas.getContext('2d');
                    if (tasksCtx) {
                        tasksChart = new Chart(tasksCtx, {
                            type: 'doughnut',
                            data: {
                                labels: ['Pendente', 'Executando', 'Concluída', 'Falhou', 'Timeout'],
                                datasets: [{
                                    data: [0, 0, 0, 0, 0],
                                    backgroundColor: ['#ffc107', '#17a2b8', '#28a745', '#dc3545', '#6c757d']
                                }]
                            },
                            options: {
                                responsive: true,
                                maintainAspectRatio: false,
                                plugins: { legend: { position: 'bottom' } }
                            }
                        });
                        console.log('Gráfico de tarefas inicializado');
                    }
                }

                // Gráfico de throughput
                const throughputCanvas = safeGetElement('throughput-chart');
                if (throughputCanvas) {
                    const throughputCtx = throughputCanvas.getContext('2d');
                    if (throughputCtx) {
                        throughputChart = new Chart(throughputCtx, {
                            type: 'line',
                            data: {
                                labels: [],
                                datasets: [{
                                    label: 'Throughput (tarefas/seg)',
                                    data: [],
                                    borderColor: '#667eea',
                                    backgroundColor: 'rgba(102, 126, 234, 0.1)',
                                    tension: 0.4
                                }]
                            },
                            options: {
                                responsive: true,
                                maintainAspectRatio: false,
                                scales: { y: { beginAtZero: true } },
                                plugins: { legend: { display: false } }
                            }
                        });
                        console.log('Gráfico de throughput inicializado');
                    }
                }
            } catch (error) {
                console.error('Erro ao inicializar gráficos:', error);
                showError('Erro ao inicializar gráficos: ' + error.message);
            }
        }

        // Inicia atualizações periódicas
        function startPeriodicUpdates() {
            if (updateInterval) {
                clearInterval(updateInterval);
            }
            updateInterval = setInterval(loadMetrics, 2000);
            console.log('Atualizações periódicas iniciadas');
        }

        // Carrega as métricas da API
        async function loadMetrics() {
            try {
                console.log('Carregando métricas...');
                const response = await fetch('/api/v1/analytics');
                if (!response.ok) {
                    throw new Error('HTTP ' + response.status);
                }

                const data = await response.json();
                console.log('Métricas carregadas:', data);
                updateDashboard(data);
                hideError();
                showDashboard();
            } catch (error) {
                console.error('Erro ao carregar métricas:', error);
                showError('Erro ao carregar métricas: ' + error.message);
                hideDashboard();
            }
        }

        // Atualiza o dashboard com novas métricas
        function updateDashboard(data) {
            try {
                if (!data || !data.metrics) {
                    console.warn('Dados inválidos recebidos:', data);
                    return;
                }

                const metrics = data.metrics;
                lastMetrics = metrics;

                // Atualiza cards de estatísticas
                safeUpdateText('queue-size', metrics.queue_size || 0);
                safeUpdateText('active-workers', metrics.active_workers || 0);
                safeUpdateText('throughput', (metrics.throughput || 0).toFixed(2));
                safeUpdateText('success-rate', (metrics.success_rate || 0).toFixed(1) + '%');
                safeUpdateText('avg-duration', (metrics.avg_duration || 0).toFixed(1) + 's');
                safeUpdateText('total-processed', metrics.tasks_processed || 0);

                // Atualiza barras de progresso
                safeUpdateProgressBar('queue-progress', metrics.queue_utilization || 0);
                safeUpdateProgressBar('worker-progress', metrics.worker_utilization || 0);

                // Atualiza labels de utilização
                safeUpdateText('queue-utilization', (metrics.queue_utilization || 0).toFixed(1) + '% utilização');
                safeUpdateText('worker-utilization', (metrics.worker_utilization || 0).toFixed(1) + '% utilização');

                // Atualiza gráficos
                updateTasksChart(metrics);
                updateThroughputChart(metrics);

                // Atualiza tabela de tarefas
                updateTasksTable(data.workers || []);

                // Atualiza timestamp
                safeUpdateText('last-update', new Date().toLocaleTimeString('pt-BR'));
            } catch (error) {
                console.error('Erro ao atualizar dashboard:', error);
                showError('Erro ao atualizar dashboard: ' + error.message);
            }
        }

        // Atualiza o gráfico de status das tarefas
        function updateTasksChart(metrics) {
            try {
                if (tasksChart && tasksChart.data && tasksChart.data.datasets && tasksChart.data.datasets[0]) {
                    tasksChart.data.datasets[0].data = [
                        metrics.tasks_pending || 0,
                        metrics.tasks_running || 0,
                        metrics.tasks_completed || 0,
                        metrics.tasks_failed || 0,
                        0 // Timeout (não implementado ainda)
                    ];
                    tasksChart.update('none'); // Atualização sem animação para melhor performance
                }
            } catch (error) {
                console.error('Erro ao atualizar gráfico de tarefas:', error);
            }
        }

        // Atualiza o gráfico de throughput
        function updateThroughputChart(metrics) {
            try {
                if (throughputChart && throughputChart.data && throughputChart.data.datasets && throughputChart.data.datasets[0]) {
                    const now = new Date().toLocaleTimeString('pt-BR', { 
                        hour: '2-digit', 
                        minute: '2-digit', 
                        second: '2-digit' 
                    });

                    // Adiciona novo ponto
                    throughputChart.data.labels.push(now);
                    throughputChart.data.datasets[0].data.push(metrics.throughput || 0);

                    // Mantém apenas os últimos 20 pontos
                    if (throughputChart.data.labels.length > 20) {
                        throughputChart.data.labels.shift();
                        throughputChart.data.datasets[0].data.shift();
                    }

                    throughputChart.update('none'); // Atualização sem animação
                }
            } catch (error) {
                console.error('Erro ao atualizar gráfico de throughput:', error);
            }
        }

        // Atualiza a tabela de tarefas
        function updateTasksTable(workers) {
            try {
                const tbody = safeGetElement('tasks-tbody');
                if (!tbody) return;

                tbody.innerHTML = '';

                if (workers && Array.isArray(workers)) {
                    workers.forEach(worker => {
                        if (worker && worker.task_id) {
                            const row = tbody.insertRow();
                            const lastTaskTime = worker.last_task ? new Date(worker.last_task).toLocaleTimeString('pt-BR') : '-';
                            row.innerHTML = '<td>' + worker.task_id + '</td><td><span class="status-badge status-running">Executando</span></td><td>100%</td><td>' + lastTaskTime + '</td><td>-</td>';
                        }
                    });
                }

                if (tbody.children.length === 0) {
                    tbody.innerHTML = '<tr><td colspan="5" style="text-align: center; color: #666;">Nenhuma tarefa ativa</td></tr>';
                }
            } catch (error) {
                console.error('Erro ao atualizar tabela de tarefas:', error);
            }
        }

        // Funções de controle de visibilidade
        function showDashboard() {
            try {
                const dashboard = safeGetElement('dashboard');
                const loading = safeGetElement('loading');
                if (dashboard) dashboard.style.display = 'block';
                if (loading) loading.style.display = 'none';
            } catch (error) {
                console.error('Erro ao mostrar dashboard:', error);
            }
        }

        function hideDashboard() {
            try {
                const dashboard = safeGetElement('dashboard');
                const loading = safeGetElement('loading');
                if (dashboard) dashboard.style.display = 'none';
                if (loading) loading.style.display = 'block';
            } catch (error) {
                console.error('Erro ao esconder dashboard:', error);
            }
        }

        function showError(message) {
            try {
                const errorElement = safeGetElement('error');
                if (errorElement) {
                    errorElement.textContent = message;
                    errorElement.style.display = 'block';
                }
            } catch (error) {
                console.error('Erro ao mostrar erro:', error);
            }
            console.error('Erro do dashboard:', message);
        }

        function hideError() {
            try {
                const errorElement = safeGetElement('error');
                if (errorElement) {
                    errorElement.style.display = 'none';
                }
            } catch (error) {
                console.error('Erro ao esconder erro:', error);
            }
        }

        // Cleanup ao sair da página
        window.addEventListener('beforeunload', function() {
            if (updateInterval) {
                clearInterval(updateInterval);
            }
        });
    </script>
</body>
</html>`

	t, err := template.New("dashboard").Parse(tmpl)
	if err != nil {
		http.Error(w, "Erro interno do servidor", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.Execute(w, nil); err != nil {
		http.Error(w, "Erro interno do servidor", http.StatusInternalServerError)
		return
	}
}

// ServeDashboardGin serve a página do dashboard para o Gin
func (h *DashboardHandler) ServeDashboardGin(c *gin.Context) {
	// Template HTML simples para evitar problemas de parsing
	tmpl := `
<!DOCTYPE html>
<html lang="pt-BR">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go-Tasker Dashboard</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', sans-serif; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); min-height: 100vh; color: #333; }
        .container { max-width: 1400px; margin: 0 auto; padding: 20px; }
        .header { text-align: center; margin-bottom: 30px; color: white; }
        .header h1 { font-size: 2.5rem; margin-bottom: 10px; text-shadow: 2px 2px 4px rgba(0,0,0,0.3); }
        .header p { font-size: 1.1rem; opacity: 0.9; }
        .stats-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 20px; margin-bottom: 30px; }
        .stat-card { background: white; border-radius: 15px; padding: 25px; box-shadow: 0 10px 30px rgba(0,0,0,0.1); transition: transform 0.3s ease; }
        .stat-card:hover { transform: translateY(-5px); }
        .stat-card h3 { color: #667eea; margin-bottom: 15px; font-size: 1.1rem; text-transform: uppercase; letter-spacing: 1px; }
        .stat-value { font-size: 2.5rem; font-weight: bold; color: #333; margin-bottom: 10px; }
        .stat-label { color: #666; font-size: 0.9rem; }
        .progress-bar { width: 100%; height: 8px; background: #e0e0e0; border-radius: 4px; overflow: hidden; margin-top: 10px; }
        .progress-fill { height: 100%; background: linear-gradient(90deg, #667eea, #764ba2); transition: width 0.3s ease; }
        .charts-section { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-bottom: 30px; }
        .chart-card { background: white; border-radius: 15px; padding: 25px; box-shadow: 0 10px 30px rgba(0,0,0,0.1); }
        .chart-card h3 { color: #667eea; margin-bottom: 20px; text-align: center; }
        .chart-container { height: 300px; position: relative; }
        .tasks-section { background: white; border-radius: 15px; padding: 25px; box-shadow: 0 10px 30px rgba(0,0,0,0.1); margin-bottom: 30px; }
        .tasks-section h3 { color: #667eea; margin-bottom: 20px; }
        .tasks-table { width: 100%; border-collapse: collapse; }
        .tasks-table th, .tasks-table td { padding: 12px; text-align: left; border-bottom: 1px solid #eee; }
        .tasks-table th { background: #f8f9fa; font-weight: 600; color: #667eea; }
        .status-badge { padding: 4px 12px; border-radius: 20px; font-size: 0.8rem; font-weight: 600; text-transform: uppercase; }
        .status-pending { background: #fff3cd; color: #856404; }
        .status-running { background: #d1ecf1; color: #0c5460; }
        .status-completed { background: #d4edda; color: #155724; }
        .status-failed { background: #f8d7da; color: #721c24; }
        .status-timeout { background: #f5c6cb; color: #721c24; }
        .refresh-info { text-align: center; color: white; margin-top: 20px; opacity: 0.8; }
        .loading { text-align: center; padding: 40px; color: #666; }
        .error { background: #f8d7da; color: #721c24; padding: 15px; border-radius: 8px; margin: 20px 0; text-align: center; }
        @media (max-width: 768px) { .charts-section { grid-template-columns: 1fr; } .stats-grid { grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); } .header h1 { font-size: 2rem; } }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🚀 Go-Tasker Dashboard</h1>
            <p>Monitoramento em tempo real do sistema de processamento de tarefas</p>
        </div>

        <div id="loading" class="loading">
            <h3>Carregando métricas...</h3>
        </div>

        <div id="error" class="error" style="display: none;"></div>

        <div id="dashboard" style="display: none;">
            <div class="stats-grid">
                <div class="stat-card">
                    <h3>📊 Fila</h3>
                    <div class="stat-value" id="queue-size">-</div>
                    <div class="stat-label">Tarefas na fila</div>
                    <div class="progress-bar">
                        <div class="progress-fill" id="queue-progress" style="width: 0%"></div>
                    </div>
                    <div class="stat-label" id="queue-utilization">0% utilização</div>
                </div>

                <div class="stat-card">
                    <h3>⚡ Workers</h3>
                    <div class="stat-value" id="active-workers">-</div>
                    <div class="stat-label">Workers ativos</div>
                    <div class="progress-bar">
                        <div class="progress-fill" id="worker-progress" style="width: 0%"></div>
                    </div>
                    <div class="stat-label" id="worker-utilization">0% utilização</div>
                </div>

                <div class="stat-card">
                    <h3>📈 Throughput</h3>
                    <div class="stat-value" id="throughput">-</div>
                    <div class="stat-label">Tarefas/segundo</div>
                </div>

                <div class="stat-card">
                    <h3>✅ Taxa de Sucesso</h3>
                    <div class="stat-value" id="success-rate">-</div>
                    <div class="stat-label">Tarefas concluídas</div>
                </div>

                <div class="stat-card">
                    <h3>⏱️ Duração Média</h3>
                    <div class="stat-value" id="avg-duration">-</div>
                    <div class="stat-label">Segundos por tarefa</div>
                </div>

                <div class="stat-card">
                    <h3>🔄 Total Processado</h3>
                    <div class="stat-value" id="total-processed">-</div>
                    <div class="stat-label">Tarefas processadas</div>
                </div>
            </div>

            <div class="charts-section">
                <div class="chart-card">
                    <h3>📊 Status das Tarefas</h3>
                    <div class="chart-container">
                        <canvas id="tasks-chart"></canvas>
                    </div>
                </div>

                <div class="chart-card">
                    <h3>📈 Histórico de Throughput</h3>
                    <div class="chart-container">
                        <canvas id="throughput-chart"></canvas>
                    </div>
                </div>
            </div>

            <div class="tasks-section">
                <h3>📋 Tarefas Recentes</h3>
                <table class="tasks-table">
                    <thead>
                        <tr>
                            <th>ID</th>
                            <th>Status</th>
                            <th>Progresso</th>
                            <th>Criada</th>
                            <th>Duração</th>
                        </tr>
                    </thead>
                    <tbody id="tasks-tbody"></tbody>
                </table>
            </div>

            <div class="refresh-info">
                <p>🔄 Atualizações automáticas a cada 2 segundos</p>
                <p>Última atualização: <span id="last-update">-</span></p>
            </div>
        </div>
    </div>

    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <script>
        // Variáveis globais
        let tasksChart = null;
        let throughputChart = null;
        let lastMetrics = null;
        let updateInterval = null;

        // Função segura para obter elementos do DOM
        function safeGetElement(id) {
            const element = document.getElementById(id);
            if (!element) {
                console.warn('Elemento não encontrado:', id);
            }
            return element;
        }

        // Função segura para atualizar texto
        function safeUpdateText(id, text) {
            const element = safeGetElement(id);
            if (element) {
                element.textContent = text;
            }
        }

        // Função segura para atualizar barra de progresso
        function safeUpdateProgressBar(id, percentage) {
            const element = safeGetElement(id);
            if (element) {
                element.style.width = Math.min(Math.max(percentage, 0), 100) + '%';
            }
        }

        // Inicialização
        document.addEventListener('DOMContentLoaded', function() {
            try {
                console.log('Inicializando dashboard...');
                initializeCharts();
                loadMetrics();
                startPeriodicUpdates();
            } catch (error) {
                console.error('Erro na inicialização:', error);
                showError('Erro na inicialização: ' + error.message);
            }
        });

        // Inicializa os gráficos
        function initializeCharts() {
            try {
                // Gráfico de status das tarefas
                const tasksCanvas = safeGetElement('tasks-chart');
                if (tasksCanvas) {
                    const tasksCtx = tasksCanvas.getContext('2d');
                    if (tasksCtx) {
                        tasksChart = new Chart(tasksCtx, {
                            type: 'doughnut',
                            data: {
                                labels: ['Pendente', 'Executando', 'Concluída', 'Falhou', 'Timeout'],
                                datasets: [{
                                    data: [0, 0, 0, 0, 0],
                                    backgroundColor: ['#ffc107', '#17a2b8', '#28a745', '#dc3545', '#6c757d']
                                }]
                            },
                            options: {
                                responsive: true,
                                maintainAspectRatio: false,
                                plugins: { legend: { position: 'bottom' } }
                            }
                        });
                        console.log('Gráfico de tarefas inicializado');
                    }
                }

                // Gráfico de throughput
                const throughputCanvas = safeGetElement('throughput-chart');
                if (throughputCanvas) {
                    const throughputCtx = throughputCanvas.getContext('2d');
                    if (throughputCtx) {
                        throughputChart = new Chart(throughputCtx, {
                            type: 'line',
                            data: {
                                labels: [],
                                datasets: [{
                                    label: 'Throughput (tarefas/seg)',
                                    data: [],
                                    borderColor: '#667eea',
                                    backgroundColor: 'rgba(102, 126, 234, 0.1)',
                                    tension: 0.4
                                }]
                            },
                            options: {
                                responsive: true,
                                maintainAspectRatio: false,
                                scales: { y: { beginAtZero: true } },
                                plugins: { legend: { display: false } }
                            }
                        });
                        console.log('Gráfico de throughput inicializado');
                    }
                }
            } catch (error) {
                console.error('Erro ao inicializar gráficos:', error);
                showError('Erro ao inicializar gráficos: ' + error.message);
            }
        }

        // Inicia atualizações periódicas
        function startPeriodicUpdates() {
            if (updateInterval) {
                clearInterval(updateInterval);
            }
            updateInterval = setInterval(loadMetrics, 2000);
            console.log('Atualizações periódicas iniciadas');
        }

        // Carrega as métricas da API
        async function loadMetrics() {
            try {
                console.log('Carregando métricas...');
                const response = await fetch('/api/v1/analytics');
                if (!response.ok) {
                    throw new Error('HTTP ' + response.status);
                }

                const data = await response.json();
                console.log('Métricas carregadas:', data);
                updateDashboard(data);
                hideError();
                showDashboard();
            } catch (error) {
                console.error('Erro ao carregar métricas:', error);
                showError('Erro ao carregar métricas: ' + error.message);
                hideDashboard();
            }
        }

        // Atualiza o dashboard com novas métricas
        function updateDashboard(data) {
            try {
                if (!data || !data.metrics) {
                    console.warn('Dados inválidos recebidos:', data);
                    return;
                }

                const metrics = data.metrics;
                lastMetrics = metrics;

                // Atualiza cards de estatísticas
                safeUpdateText('queue-size', metrics.queue_size || 0);
                safeUpdateText('active-workers', metrics.active_workers || 0);
                safeUpdateText('throughput', (metrics.throughput || 0).toFixed(2));
                safeUpdateText('success-rate', (metrics.success_rate || 0).toFixed(1) + '%');
                safeUpdateText('avg-duration', (metrics.avg_duration || 0).toFixed(1) + 's');
                safeUpdateText('total-processed', metrics.tasks_processed || 0);

                // Atualiza barras de progresso
                safeUpdateProgressBar('queue-progress', metrics.queue_utilization || 0);
                safeUpdateProgressBar('worker-progress', metrics.worker_utilization || 0);

                // Atualiza labels de utilização
                safeUpdateText('queue-utilization', (metrics.queue_utilization || 0).toFixed(1) + '% utilização');
                safeUpdateText('worker-utilization', (metrics.worker_utilization || 0).toFixed(1) + '% utilização');

                // Atualiza gráficos
                updateTasksChart(metrics);
                updateThroughputChart(metrics);

                // Atualiza tabela de tarefas
                updateTasksTable(data.workers || []);

                // Atualiza timestamp
                safeUpdateText('last-update', new Date().toLocaleTimeString('pt-BR'));
            } catch (error) {
                console.error('Erro ao atualizar dashboard:', error);
                showError('Erro ao atualizar dashboard: ' + error.message);
            }
        }

        // Atualiza o gráfico de status das tarefas
        function updateTasksChart(metrics) {
            try {
                if (tasksChart && tasksChart.data && tasksChart.data.datasets && tasksChart.data.datasets[0]) {
                    tasksChart.data.datasets[0].data = [
                        metrics.tasks_pending || 0,
                        metrics.tasks_running || 0,
                        metrics.tasks_completed || 0,
                        metrics.tasks_failed || 0,
                        0 // Timeout (não implementado ainda)
                    ];
                    tasksChart.update('none'); // Atualização sem animação para melhor performance
                }
            } catch (error) {
                console.error('Erro ao atualizar gráfico de tarefas:', error);
            }
        }

        // Atualiza o gráfico de throughput
        function updateThroughputChart(metrics) {
            try {
                if (throughputChart && throughputChart.data && throughputChart.data.datasets && throughputChart.data.datasets[0]) {
                    const now = new Date().toLocaleTimeString('pt-BR', { 
                        hour: '2-digit', 
                        minute: '2-digit', 
                        second: '2-digit' 
                    });

                    // Adiciona novo ponto
                    throughputChart.data.labels.push(now);
                    throughputChart.data.datasets[0].data.push(metrics.throughput || 0);

                    // Mantém apenas os últimos 20 pontos
                    if (throughputChart.data.labels.length > 20) {
                        throughputChart.data.labels.shift();
                        throughputChart.data.datasets[0].data.shift();
                    }

                    throughputChart.update('none'); // Atualização sem animação
                }
            } catch (error) {
                console.error('Erro ao atualizar gráfico de throughput:', error);
            }
        }

        // Atualiza a tabela de tarefas
        function updateTasksTable(workers) {
            try {
                const tbody = safeGetElement('tasks-tbody');
                if (!tbody) return;

                tbody.innerHTML = '';

                if (workers && Array.isArray(workers)) {
                    workers.forEach(worker => {
                        if (worker && worker.task_id) {
                            const row = tbody.insertRow();
                            const lastTaskTime = worker.last_task ? new Date(worker.last_task).toLocaleTimeString('pt-BR') : '-';
                            row.innerHTML = '<td>' + worker.task_id + '</td><td><span class="status-badge status-running">Executando</span></td><td>100%</td><td>' + lastTaskTime + '</td><td>-</td>';
                        }
                    });
                }

                if (tbody.children.length === 0) {
                    tbody.innerHTML = '<tr><td colspan="5" style="text-align: center; color: #666;">Nenhuma tarefa ativa</td></tr>';
                }
            } catch (error) {
                console.error('Erro ao atualizar tabela de tarefas:', error);
            }
        }

        // Funções de controle de visibilidade
        function showDashboard() {
            try {
                const dashboard = safeGetElement('dashboard');
                const loading = safeGetElement('loading');
                if (dashboard) dashboard.style.display = 'block';
                if (loading) loading.style.display = 'none';
            } catch (error) {
                console.error('Erro ao mostrar dashboard:', error);
            }
        }

        function hideDashboard() {
            try {
                const dashboard = safeGetElement('dashboard');
                const loading = safeGetElement('loading');
                if (dashboard) dashboard.style.display = 'none';
                if (loading) loading.style.display = 'block';
            } catch (error) {
                console.error('Erro ao esconder dashboard:', error);
            }
        }

        function showError(message) {
            try {
                const errorElement = safeGetElement('error');
                if (errorElement) {
                    errorElement.textContent = message;
                    errorElement.style.display = 'block';
                }
            } catch (error) {
                console.error('Erro ao mostrar erro:', error);
            }
            console.error('Erro do dashboard:', message);
        }

        function hideError() {
            try {
                const errorElement = safeGetElement('error');
                if (errorElement) {
                    errorElement.style.display = 'none';
                }
            } catch (error) {
                console.error('Erro ao esconder erro:', error);
            }
        }

        // Cleanup ao sair da página
        window.addEventListener('beforeunload', function() {
            if (updateInterval) {
                clearInterval(updateInterval);
            }
        });
    </script>
</body>
</html>`

	t, err := template.New("dashboard").Parse(tmpl)
	if err != nil {
		c.String(http.StatusInternalServerError, "Erro interno do servidor")
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := t.Execute(c.Writer, nil); err != nil {
		c.String(http.StatusInternalServerError, "Erro interno do servidor")
		return
	}
}

// ServeTimelineDashboardGin serve o dashboard com timeline visual usando Gin
func (h *DashboardHandler) ServeTimelineDashboardGin(c *gin.Context) {
	// Template HTML para dashboard com timeline visual
	tmpl := `
<!DOCTYPE html>
<html lang="pt-BR">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go-Tasker - Timeline Dashboard</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', sans-serif; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); min-height: 100vh; color: #333; }
        .container { max-width: 1600px; margin: 0 auto; padding: 20px; }
        .header { text-align: center; margin-bottom: 30px; color: white; }
        .header h1 { font-size: 2.5rem; margin-bottom: 10px; text-shadow: 2px 2px 4px rgba(0,0,0,0.3); }
        .header p { font-size: 1.1rem; opacity: 0.9; }
        
        .stats-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 15px; margin-bottom: 30px; }
        .stat-card { background: white; border-radius: 12px; padding: 20px; box-shadow: 0 8px 25px rgba(0,0,0,0.1); }
        .stat-card h3 { color: #667eea; margin-bottom: 10px; font-size: 1rem; text-transform: uppercase; letter-spacing: 1px; }
        .stat-value { font-size: 2rem; font-weight: bold; color: #333; margin-bottom: 5px; }
        .stat-label { color: #666; font-size: 0.85rem; }
        
        .timeline-section { background: white; border-radius: 15px; padding: 25px; box-shadow: 0 10px 30px rgba(0,0,0,0.1); margin-bottom: 30px; }
        .timeline-section h3 { color: #667eea; margin-bottom: 20px; font-size: 1.3rem; }
        
        .timeline-container { height: 600px; overflow-y: auto; border: 1px solid #eee; border-radius: 8px; padding: 20px; background: #f8f9fa; }
        
        .timeline-event { 
            display: flex; 
            align-items: center; 
            margin-bottom: 12px; 
            padding: 15px; 
            background: white; 
            border-radius: 8px; 
            box-shadow: 0 2px 8px rgba(0,0,0,0.08); 
            border-left: 4px solid #667eea; 
            transition: all 0.3s ease;
        }
        .timeline-event:hover { transform: translateX(5px); box-shadow: 0 4px 15px rgba(0,0,0,0.15); }
        .timeline-event.created { border-left-color: #28a745; }
        .timeline-event.started { border-left-color: #007bff; }
        .timeline-event.completed { border-left-color: #28a745; }
        .timeline-event.failed { border-left-color: #dc3545; }
        .timeline-event.checkpoint { border-left-color: #ffc107; }
        
        .timeline-icon { font-size: 1.5rem; margin-right: 15px; }
        .timeline-content { flex: 1; }
        .timeline-message { font-weight: 600; margin-bottom: 5px; color: #333; }
        .timeline-details { font-size: 0.9rem; color: #666; }
        .timeline-time { font-size: 0.8rem; color: #999; margin-left: 15px; white-space: nowrap; }
        
        .progress-bar { width: 100%; height: 6px; background: #e0e0e0; border-radius: 3px; overflow: hidden; margin-top: 8px; }
        .progress-fill { height: 100%; background: linear-gradient(90deg, #667eea, #764ba2); transition: width 0.3s ease; }
        
        .status-badge { 
            display: inline-block;
            padding: 4px 12px; 
            border-radius: 20px; 
            font-size: 0.75rem; 
            font-weight: 600; 
            text-transform: uppercase;
            margin-left: 10px;
        }
        .status-pending { background: #fff3cd; color: #856404; }
        .status-running { background: #d1ecf1; color: #0c5460; }
        .status-completed { background: #d4edda; color: #155724; }
        .status-failed { background: #f8d7da; color: #721c24; }
        
        .loading { text-align: center; padding: 40px; color: #666; }
        .error { background: #f8d7da; color: #721c24; padding: 15px; border-radius: 8px; margin: 20px 0; text-align: center; }
        .refresh-info { text-align: center; color: white; margin-top: 20px; opacity: 0.8; }
        
        .filters { background: white; border-radius: 12px; padding: 20px; margin-bottom: 20px; box-shadow: 0 8px 25px rgba(0,0,0,0.1); }
        .filter-group { display: flex; gap: 15px; align-items: center; flex-wrap: wrap; }
        .filter-group label { font-weight: 600; color: #667eea; }
        .filter-group select, .filter-group input { padding: 8px 12px; border: 1px solid #ddd; border-radius: 6px; font-size: 0.9rem; }
        .filter-group button { padding: 8px 16px; background: #667eea; color: white; border: none; border-radius: 6px; cursor: pointer; font-weight: 600; }
        .filter-group button:hover { background: #5a6fd8; }
        
        @media (max-width: 768px) { 
            .stats-grid { grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); } 
            .header h1 { font-size: 2rem; } 
            .filter-group { flex-direction: column; align-items: stretch; }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>⏰ Go-Tasker Timeline Dashboard</h1>
            <p>Visualização em tempo real da linha do tempo de tarefas</p>
        </div>

        <div id="loading" class="loading">
            <h3>Carregando timeline...</h3>
        </div>

        <div id="error" class="error" style="display: none;"></div>

        <div id="dashboard" style="display: none;">
            <div class="stats-grid">
                <div class="stat-card">
                    <h3>📊 Total de Eventos</h3>
                    <div class="stat-value" id="total-events">-</div>
                    <div class="stat-label">Eventos na timeline</div>
                </div>
                <div class="stat-card">
                    <h3>✅ Tarefas Concluídas</h3>
                    <div class="stat-value" id="completed-tasks">-</div>
                    <div class="stat-label">Sucessos</div>
                </div>
                <div class="stat-card">
                    <h3>❌ Tarefas Falharam</h3>
                    <div class="stat-value" id="failed-tasks">-</div>
                    <div class="stat-label">Falhas</div>
                </div>
                <div class="stat-card">
                    <h3>⏳ Tarefas Pendentes</h3>
                    <div class="stat-value" id="pending-tasks">-</div>
                    <div class="stat-label">Aguardando</div>
                </div>
                <div class="stat-card">
                    <h3>🔄 Tarefas Executando</h3>
                    <div class="stat-value" id="running-tasks">-</div>
                    <div class="stat-label">Em progresso</div>
                </div>
            </div>

            <div class="filters">
                <div class="filter-group">
                    <label>Filtrar por Status:</label>
                    <select id="status-filter">
                        <option value="">Todos os status</option>
                        <option value="created">Criadas</option>
                        <option value="started">Iniciadas</option>
                        <option value="completed">Concluídas</option>
                        <option value="failed">Falharam</option>
                    </select>
                    
                    <label>Ordenar por:</label>
                    <select id="sort-filter">
                        <option value="timestamp-desc">Mais recentes primeiro</option>
                        <option value="timestamp-asc">Mais antigas primeiro</option>
                        <option value="task-id">ID da Tarefa</option>
                    </select>
                    
                    <button onclick="applyFilters()">Aplicar Filtros</button>
                    <button onclick="clearFilters()">Limpar Filtros</button>
                </div>
            </div>

            <div class="timeline-section">
                <h3>⏰ Linha do Tempo de Eventos</h3>
                <div class="timeline-container" id="timeline-container">
                    <div style="text-align: center; color: #666; padding: 40px;">
                        <h4>Carregando eventos...</h4>
                    </div>
                </div>
            </div>

            <div class="refresh-info">
                <p>🔄 Atualizações automáticas a cada 3 segundos</p>
                <p>Última atualização: <span id="last-update">-</span></p>
            </div>
        </div>
    </div>

    <script>
        // Variáveis globais
        let timelineData = [];
        let updateInterval = null;
        let currentFilters = { status: '', sort: 'timestamp-desc' };

        // Função segura para obter elementos do DOM
        function safeGetElement(id) {
            const element = document.getElementById(id);
            if (!element) {
                console.warn('Elemento não encontrado:', id);
            }
            return element;
        }

        // Função segura para atualizar texto
        function safeUpdateText(id, text) {
            const element = safeGetElement(id);
            if (element) {
                element.textContent = text;
            }
        }

        // Inicialização
        document.addEventListener('DOMContentLoaded', function() {
            try {
                console.log('Inicializando Timeline Dashboard...');
                loadTimeline();
                startPeriodicUpdates();
            } catch (error) {
                console.error('Erro na inicialização:', error);
                showError('Erro na inicialização: ' + error.message);
            }
        });

        // Carrega a timeline
        async function loadTimeline() {
            try {
                const response = await fetch('/api/v1/timeline');
                if (!response.ok) {
                    throw new Error('HTTP ' + response.status);
                }
                
                const data = await response.json();
                timelineData = data.timeline || [];
                
                updateStats();
                renderTimeline();
                showDashboard();
                hideError();
                
                console.log('Timeline carregada:', timelineData.length, 'eventos');
            } catch (error) {
                console.error('Erro ao carregar timeline:', error);
                showError('Erro ao carregar timeline: ' + error.message);
            }
        }

        // Atualiza estatísticas
        function updateStats() {
            const stats = {
                total: timelineData.length,
                completed: timelineData.filter(e => e.event_type === 'completed').length,
                failed: timelineData.filter(e => e.event_type === 'failed').length,
                pending: timelineData.filter(e => e.status === 'pending').length,
                running: timelineData.filter(e => e.status === 'running').length
            };

            safeUpdateText('total-events', stats.total);
            safeUpdateText('completed-tasks', stats.completed);
            safeUpdateText('failed-tasks', stats.failed);
            safeUpdateText('pending-tasks', stats.pending);
            safeUpdateText('running-tasks', stats.running);
        }

        // Renderiza a timeline
        function renderTimeline() {
            const container = safeGetElement('timeline-container');
            if (!container) return;

            // Aplica filtros
            let filteredData = applyFiltersToData(timelineData);
            
            if (filteredData.length === 0) {
                container.innerHTML = '<div style="text-align: center; color: #666; padding: 40px;"><h4>Nenhum evento encontrado com os filtros aplicados</h4></div>';
                return;
            }

            container.innerHTML = filteredData.map(event => createEventHTML(event)).join('');
        }

        // Cria HTML para um evento
        function createEventHTML(event) {
            const time = new Date(event.timestamp).toLocaleTimeString('pt-BR', { 
                hour: '2-digit', 
                minute: '2-digit', 
                second: '2-digit' 
            });

            const statusBadge = event.status ? 
                '<span class="status-badge status-' + event.status + '">' + getStatusText(event.status) + '</span>' : '';

            const progressBar = event.progress > 0 ? 
                '<div class="progress-bar"><div class="progress-fill" style="width: ' + event.progress + '%"></div></div>' : '';

            return '<div class="timeline-event ' + event.event_type + '"><div class="timeline-icon">' + getEventIcon(event.event_type) + '</div><div class="timeline-content"><div class="timeline-message">' + event.message + statusBadge + '</div><div class="timeline-details">ID: ' + event.task_id + ' | Progresso: ' + (event.progress || 0) + '%' + progressBar + '</div></div><div class="timeline-time">' + time + '</div></div>';
        }

        // Obtém ícone para o tipo de evento
        function getEventIcon(eventType) {
            const icons = {
                'created': '📝',
                'started': '🚀',
                'completed': '✅',
                'failed': '❌',
                'checkpoint': '📊'
            };
            return icons[eventType] || '📋';
        }

        // Obtém texto para o status
        function getStatusText(status) {
            const texts = {
                'pending': 'Pendente',
                'running': 'Executando',
                'completed': 'Concluída',
                'failed': 'Falhou'
            };
            return texts[status] || status;
        }

        // Aplica filtros aos dados
        function applyFiltersToData(data) {
            let filtered = [...data];

            // Filtro por status
            if (currentFilters.status) {
                filtered = filtered.filter(e => e.event_type === currentFilters.status);
            }

            // Ordenação
            switch (currentFilters.sort) {
                case 'timestamp-asc':
                    filtered.sort((a, b) => new Date(a.timestamp) - new Date(b.timestamp));
                    break;
                case 'timestamp-desc':
                    filtered.sort((a, b) => new Date(b.timestamp) - new Date(a.timestamp));
                    break;
                case 'task-id':
                    filtered.sort((a, b) => a.task_id.localeCompare(b.task_id));
                    break;
            }

            return filtered;
        }

        // Aplica filtros
        function applyFilters() {
            const statusFilter = safeGetElement('status-filter');
            const sortFilter = safeGetElement('sort-filter');
            
            if (statusFilter) currentFilters.status = statusFilter.value;
            if (sortFilter) currentFilters.sort = sortFilter.value;
            
            renderTimeline();
        }

        // Limpa filtros
        function clearFilters() {
            currentFilters = { status: '', sort: 'timestamp-desc' };
            
            const statusFilter = safeGetElement('status-filter');
            const sortFilter = safeGetElement('sort-filter');
            
            if (statusFilter) statusFilter.value = '';
            if (sortFilter) sortFilter.value = 'timestamp-desc';
            
            renderTimeline();
        }

        // Inicia atualizações periódicas
        function startPeriodicUpdates() {
            updateInterval = setInterval(async () => {
                try {
                    await loadTimeline();
                    safeUpdateText('last-update', new Date().toLocaleTimeString('pt-BR'));
                } catch (error) {
                    console.error('Erro na atualização automática:', error);
                }
            }, 3000); // Atualiza a cada 3 segundos
        }

        // Funções de controle de visibilidade
        function showDashboard() {
            try {
                const dashboard = safeGetElement('dashboard');
                const loading = safeGetElement('loading');
                if (dashboard) dashboard.style.display = 'block';
                if (loading) loading.style.display = 'none';
            } catch (error) {
                console.error('Erro ao mostrar dashboard:', error);
            }
        }

        function hideDashboard() {
            try {
                const dashboard = safeGetElement('dashboard');
                const loading = safeGetElement('loading');
                if (dashboard) dashboard.style.display = 'none';
                if (loading) loading.style.display = 'block';
            } catch (error) {
                console.error('Erro ao esconder dashboard:', error);
            }
        }

        function showError(message) {
            try {
                const errorElement = safeGetElement('error');
                if (errorElement) {
                    errorElement.textContent = message;
                    errorElement.style.display = 'block';
                }
            } catch (error) {
                console.error('Erro ao mostrar erro:', error);
            }
            console.error('Erro do dashboard:', message);
        }

        function hideError() {
            try {
                const errorElement = safeGetElement('error');
                if (errorElement) {
                    errorElement.style.display = 'none';
                }
            } catch (error) {
                console.error('Erro ao esconder erro:', error);
            }
        }

        // Cleanup ao sair da página
        window.addEventListener('beforeunload', function() {
            if (updateInterval) {
                clearInterval(updateInterval);
            }
        });
    </script>
</body>
</html>`

	t, err := template.New("timeline-dashboard").Parse(tmpl)
	if err != nil {
		c.String(http.StatusInternalServerError, "Erro interno do servidor")
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := t.Execute(c.Writer, nil); err != nil {
		c.String(http.StatusInternalServerError, "Erro interno do servidor")
		return
	}
}
