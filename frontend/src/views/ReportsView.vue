<template>
  <div class="space-y-6 animate-in fade-in duration-200">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <h2 class="text-xl font-bold text-slate-900">Portfolio & Audit Reporting</h2>
        <p class="text-xs text-slate-500 mt-0.5">Export structured data tables, audit summaries, and printable portfolio briefings</p>
      </div>

      <div class="flex items-center space-x-2">
        <button
          type="button"
          @click="exportSystemsCSV"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-white border border-slate-200 text-slate-700 hover:bg-slate-50 shadow-xs transition-colors cursor-pointer"
        >
          <AppIcon name="documents" size="14" className="mr-1.5 text-slate-400" />
          Export Systems CSV
        </button>
        <button
          type="button"
          @click="exportTasksCSV"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-white border border-slate-200 text-slate-700 hover:bg-slate-50 shadow-xs transition-colors cursor-pointer"
        >
          <AppIcon name="tasks" size="14" className="mr-1.5 text-slate-400" />
          Export Tasks CSV
        </button>
        <button
          type="button"
          @click="printReport"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 shadow-sm transition-colors cursor-pointer"
        >
          Print / PDF Report
        </button>
      </div>
    </div>

    <!-- Quick Report Tiles (Section 21) -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card hover:border-slate-300 transition-all">
        <span class="text-xs font-bold uppercase tracking-wider text-slate-400 block mb-1">Portfolio Report</span>
        <h3 class="text-base font-bold text-slate-900">Executive Briefing</h3>
        <p class="text-xs text-slate-500 mt-1 leading-relaxed">High-level summary of {{ systems.length }} digital systems, progress variance, and health classification.</p>
        <div class="mt-4 pt-3 border-t border-slate-100 flex justify-between items-center text-xs">
          <span class="text-slate-600 font-bold">{{ systems.length }} Systems</span>
          <button type="button" @click="exportSystemsCSV" class="text-blue-600 font-semibold hover:underline cursor-pointer">Download &rarr;</button>
        </div>
      </div>

      <div class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card hover:border-slate-300 transition-all">
        <span class="text-xs font-bold uppercase tracking-wider text-slate-400 block mb-1">Tasks & Sprints</span>
        <h3 class="text-base font-bold text-slate-900">Task Velocity Log</h3>
        <p class="text-xs text-slate-500 mt-1 leading-relaxed">Complete breakdown of all engineering tickets across Kanban states and subtasks.</p>
        <div class="mt-4 pt-3 border-t border-slate-100 flex justify-between items-center text-xs">
          <span class="text-slate-600 font-bold">{{ stats ? stats.total_tasks : 0 }} Tasks</span>
          <button type="button" @click="exportTasksCSV" class="text-blue-600 font-semibold hover:underline cursor-pointer">Download &rarr;</button>
        </div>
      </div>

      <div class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card hover:border-slate-300 transition-all">
        <span class="text-xs font-bold uppercase tracking-wider text-slate-400 block mb-1">Risk Register</span>
        <h3 class="text-base font-bold text-slate-900">Mitigation Audit</h3>
        <p class="text-xs text-slate-500 mt-1 leading-relaxed">Matrix of critical and high risks, mitigation owners, and status tracking.</p>
        <div class="mt-4 pt-3 border-t border-slate-100 flex justify-between items-center text-xs">
          <span :class="['font-bold', (stats && ((stats.critical_issues || 0) + (stats.critical_risks || 0)) > 0) ? 'text-rose-600' : 'text-slate-600']">
            {{ stats ? ((stats.critical_issues || 0) + (stats.critical_risks || 0)) : 0 }} Critical/High
          </span>
          <router-link to="/risks-issues" class="text-blue-600 font-semibold hover:underline">View &rarr;</router-link>
        </div>
      </div>

      <div class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card hover:border-slate-300 transition-all">
        <span class="text-xs font-bold uppercase tracking-wider text-slate-400 block mb-1">Release History</span>
        <h3 class="text-base font-bold text-slate-900">Deployment Pipeline</h3>
        <p class="text-xs text-slate-500 mt-1 leading-relaxed">Audit log of version deployments, QA sign-offs, and production approvals.</p>
        <div class="mt-4 pt-3 border-t border-slate-100 flex justify-between items-center text-xs">
          <span class="text-emerald-600 font-bold">{{ stats ? stats.total_releases : 0 }} Releases</span>
          <router-link to="/releases" class="text-blue-600 font-semibold hover:underline">View &rarr;</router-link>
        </div>
      </div>
    </div>

    <!-- Printable Portfolio Data Table Preview -->
    <div class="bg-white border border-slate-200/80 rounded-2xl shadow-card overflow-hidden">
      <div class="p-5 border-b border-slate-100 flex items-center justify-between">
        <div>
          <h3 class="text-sm font-bold text-slate-900">Executive Summary Table Preview</h3>
          <p class="text-xs text-slate-500">Live snapshot of systems status and completion target</p>
        </div>
        <span class="text-xs text-slate-400">Snapshot generated: {{ currentDate }}</span>
      </div>

      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs text-slate-600">
          <thead class="bg-slate-50 uppercase text-[10px] font-bold text-slate-400 tracking-wider border-b border-slate-100">
            <tr>
              <th class="py-3 px-4">Code</th>
              <th class="py-3 px-4">System Name</th>
              <th class="py-3 px-4">Category</th>
              <th class="py-3 px-4">Health Status</th>
              <th class="py-3 px-4">Progress</th>
              <th class="py-3 px-4">Owner</th>
              <th class="py-3 px-4">Target Due</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="sys in systems" :key="sys.id" class="hover:bg-slate-50/70">
              <td class="py-3.5 px-4 font-mono font-bold text-slate-900">{{ sys.code }}</td>
              <td class="py-3.5 px-4 font-bold text-slate-800">{{ sys.name }}</td>
              <td class="py-3.5 px-4 text-slate-600">{{ sys.category }}</td>
              <td class="py-3.5 px-4">
                <HealthBadge :status="sys.status" />
              </td>
              <td class="py-3.5 px-4 font-black text-slate-900">{{ Math.round(sys.progress) }}%</td>
              <td class="py-3.5 px-4 text-slate-700">{{ sys.owner }}</td>
              <td class="py-3.5 px-4 text-slate-600 font-medium">{{ sys.target_completion }}</td>
            </tr>
            <tr v-if="!systems || systems.length === 0">
              <td colspan="7" class="py-8 text-center text-slate-400">
                No systems found in portfolio.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script>
import AppIcon from '../components/common/AppIcon.vue';
import HealthBadge from '../components/common/HealthBadge.vue';
import api from '@/api/client';

export default {
  name: 'ReportsView',
  components: { AppIcon, HealthBadge },
  data() {
    return {
      systems: [],
      stats: null,
      currentDate: new Date().toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' }),
    };
  },
  mounted() {
    this.fetchSystems();
    this.fetchStats();
  },
  methods: {
    async fetchSystems() {
      try {
        const res = await api.get('/systems');
        this.systems = res.data || [];
      } catch (e) {
        console.error('Failed to load systems for report', e);
      }
    },
    async fetchStats() {
      try {
        const res = await api.get('/dashboard/stats');
        this.stats = res.data;
      } catch (e) {
        console.error('Failed to load report stats', e);
      }
    },
    exportSystemsCSV() {
      window.location.href = '/api/v1/reports/export-systems';
    },
    exportTasksCSV() {
      window.location.href = '/api/v1/reports/export-tasks';
    },
    printReport() {
      window.print();
    },
  },
};
</script>
