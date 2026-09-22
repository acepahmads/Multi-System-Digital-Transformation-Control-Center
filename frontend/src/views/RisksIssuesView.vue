<template>
  <div class="space-y-6 animate-in fade-in duration-200">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <h2 class="text-xl font-bold text-slate-900">Risks & Issues Management</h2>
        <p class="text-xs text-slate-500 mt-0.5">
          Proactive risk mitigation matrix vs. realized production issue triage & resolution tracking
        </p>
      </div>

      <div class="flex items-center space-x-2">
        <button
          type="button"
          @click="showCreateRiskModal = true"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-white border border-slate-200 text-slate-700 hover:bg-slate-50 shadow-xs transition-colors"
        >
          <AppIcon name="plus" size="14" className="mr-1.5 text-slate-400" />
          Log Risk
        </button>
        <button
          type="button"
          @click="showCreateIssueModal = true"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 shadow-sm transition-colors"
        >
          <AppIcon name="alert-triangle" size="14" className="mr-1.5" />
          Report Issue
        </button>
      </div>
    </div>

    <!-- Severity Summary Dashboard (Section 15) -->
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
      <div class="bg-white border border-slate-200/80 rounded-xl p-4 shadow-card flex items-center justify-between">
        <div>
          <span class="text-[10px] uppercase font-bold text-rose-600 tracking-wider">Critical Severity</span>
          <span class="text-2xl font-black text-rose-700 block mt-0.5">{{ riskCounts.critical || 1 }}</span>
        </div>
        <div class="w-9 h-9 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center font-bold">
          !
        </div>
      </div>

      <div class="bg-white border border-slate-200/80 rounded-xl p-4 shadow-card flex items-center justify-between">
        <div>
          <span class="text-[10px] uppercase font-bold text-amber-600 tracking-wider">High Severity</span>
          <span class="text-2xl font-black text-amber-700 block mt-0.5">{{ riskCounts.high || 1 }}</span>
        </div>
        <div class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center font-bold">
          ▲
        </div>
      </div>

      <div class="bg-white border border-slate-200/80 rounded-xl p-4 shadow-card flex items-center justify-between">
        <div>
          <span class="text-[10px] uppercase font-bold text-blue-600 tracking-wider">Medium Severity</span>
          <span class="text-2xl font-black text-blue-700 block mt-0.5">{{ riskCounts.medium || 2 }}</span>
        </div>
        <div class="w-9 h-9 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center font-bold">
          ●
        </div>
      </div>

      <div class="bg-white border border-slate-200/80 rounded-xl p-4 shadow-card flex items-center justify-between">
        <div>
          <span class="text-[10px] uppercase font-bold text-slate-500 tracking-wider">Low Severity</span>
          <span class="text-2xl font-black text-slate-700 block mt-0.5">{{ riskCounts.low || 1 }}</span>
        </div>
        <div class="w-9 h-9 rounded-xl bg-slate-100 text-slate-600 flex items-center justify-center font-bold">
          ▽
        </div>
      </div>
    </div>

    <!-- Toggle between Risks Register and Active Issues -->
    <div class="flex items-center space-x-2 border-b border-slate-200 pb-2 text-xs font-bold">
      <button
        type="button"
        :class="['px-4 py-2 rounded-xl transition-all', activeSection === 'risks' ? 'bg-blue-600 text-white shadow-xs' : 'bg-slate-100 text-slate-600 hover:bg-slate-200']"
        @click="activeSection = 'risks'"
      >
        Risks Register (Prospective Uncertainties)
      </button>
      <button
        type="button"
        :class="['px-4 py-2 rounded-xl transition-all', activeSection === 'issues' ? 'bg-rose-600 text-white shadow-xs' : 'bg-slate-100 text-slate-600 hover:bg-slate-200']"
        @click="activeSection = 'issues'"
      >
        Active Issues (Realized Incidents)
      </button>
    </div>

    <!-- SECTION 1: RISKS REGISTER -->
    <div v-if="activeSection === 'risks'" class="space-y-4">
      <div class="bg-white border border-slate-200/80 rounded-2xl shadow-card overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs text-slate-600">
            <thead class="bg-slate-50 border-b border-slate-100 uppercase text-[10px] font-bold tracking-wider text-slate-400">
              <tr>
                <th class="py-3 px-4">Risk Item & System</th>
                <th class="py-3 px-4">Impact</th>
                <th class="py-3 px-4">Probability</th>
                <th class="py-3 px-4">Severity</th>
                <th class="py-3 px-4">Owner</th>
                <th class="py-3 px-4">Mitigation Strategy</th>
                <th class="py-3 px-4">Status</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="risk in risks" :key="risk.id" class="hover:bg-slate-50/70 transition-colors">
                <td class="py-3.5 px-4 max-w-xs">
                  <span class="text-[10px] font-bold text-blue-600 uppercase block">
                    {{ risk.system_name || 'System' }}
                  </span>
                  <span class="font-bold text-slate-900 block leading-snug">{{ risk.title }}</span>
                  <p class="text-[11px] text-slate-500 mt-0.5 line-clamp-1">{{ risk.description }}</p>
                </td>
                <td class="py-3.5 px-4 font-semibold text-slate-800">{{ risk.impact }}</td>
                <td class="py-3.5 px-4 text-slate-600">{{ risk.probability }}</td>
                <td class="py-3.5 px-4">
                  <span :class="['font-bold px-2 py-0.5 rounded-full text-[10px]', getSeverityClass(risk.severity)]">
                    {{ risk.severity }}
                  </span>
                </td>
                <td class="py-3.5 px-4 text-slate-700 font-medium">{{ risk.owner }}</td>
                <td class="py-3.5 px-4 max-w-sm text-[11px] text-slate-600 leading-relaxed">
                  {{ risk.mitigation }}
                </td>
                <td class="py-3.5 px-4">
                  <span class="font-semibold text-[11px] text-slate-700 bg-slate-100 px-2 py-0.5 rounded-md">
                    {{ risk.status }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- SECTION 2: ACTIVE ISSUES (Section 16) -->
    <div v-else class="space-y-4">
      <div class="bg-white border border-slate-200/80 rounded-2xl shadow-card overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs text-slate-600">
            <thead class="bg-slate-50 border-b border-slate-100 uppercase text-[10px] font-bold tracking-wider text-slate-400">
              <tr>
                <th class="py-3 px-4">Issue & System</th>
                <th class="py-3 px-4">Severity</th>
                <th class="py-3 px-4">Status</th>
                <th class="py-3 px-4">Owner</th>
                <th class="py-3 px-4">Resolution Details</th>
                <th class="py-3 px-4">Logged</th>
                <th class="py-3 px-4 text-right">Quick Action</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="iss in issues" :key="iss.id" class="hover:bg-slate-50/70 transition-colors">
                <td class="py-3.5 px-4 max-w-xs">
                  <span class="text-[10px] font-bold text-blue-600 uppercase block">
                    {{ iss.system_name || 'System' }}
                  </span>
                  <span class="font-bold text-slate-900 block leading-snug">{{ iss.title }}</span>
                  <p class="text-[11px] text-slate-500 mt-0.5 line-clamp-1">{{ iss.description }}</p>
                </td>
                <td class="py-3.5 px-4">
                  <span :class="['font-bold px-2 py-0.5 rounded-full text-[10px]', getSeverityClass(iss.severity)]">
                    {{ iss.severity }}
                  </span>
                </td>
                <td class="py-3.5 px-4">
                  <span :class="['font-bold px-2.5 py-0.5 rounded-full text-[10px]', getIssueStatusClass(iss.status)]">
                    ● {{ iss.status }}
                  </span>
                </td>
                <td class="py-3.5 px-4 font-medium text-slate-700">{{ iss.owner }}</td>
                <td class="py-3.5 px-4 max-w-sm text-[11px] text-slate-600 leading-relaxed">
                  {{ iss.resolution || 'Investigation underway...' }}
                </td>
                <td class="py-3.5 px-4 text-slate-400 text-[11px]">{{ iss.created_date }}</td>
                <td class="py-3.5 px-4 text-right">
                  <button
                    v-if="iss.status !== 'RESOLVED' && iss.status !== 'CLOSED'"
                    type="button"
                    class="text-xs font-semibold text-emerald-600 hover:text-emerald-800 bg-emerald-50 px-2 py-1 rounded"
                    @click="resolveIssue(iss)"
                  >
                    Mark Resolved
                  </button>
                  <span v-else class="text-xs text-slate-400 italic">Resolved</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Create Risk Modal -->
    <Modal
      :isOpen="showCreateRiskModal"
      title="Record New Risk"
      subtitle="Anticipate potential project uncertainties and define mitigations"
      maxWidth="lg"
      @close="showCreateRiskModal = false"
    >
      <form @submit.prevent="createRisk" class="space-y-4 text-xs">
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Target System</label>
          <select
            v-model="newRisk.system_id"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
          >
            <option v-for="sys in systems" :key="sys.id" :value="sys.id">
              {{ sys.name }}
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Risk Title</label>
          <input
            v-model="newRisk.title"
            type="text"
            required
            placeholder="e.g. Third-Party Gateway API Deprecation"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Impact</label>
            <select
              v-model="newRisk.impact"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Critical">Critical</option>
              <option value="High">High</option>
              <option value="Medium">Medium</option>
              <option value="Low">Low</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Probability</label>
            <select
              v-model="newRisk.probability"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="High">High</option>
              <option value="Medium">Medium</option>
              <option value="Low">Low</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Severity</label>
            <select
              v-model="newRisk.severity"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Critical">Critical</option>
              <option value="High">High</option>
              <option value="Medium">Medium</option>
              <option value="Low">Low</option>
            </select>
          </div>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Mitigation Action Plan</label>
          <textarea
            v-model="newRisk.mitigation"
            rows="3"
            placeholder="Actions to neutralize or reduce impact..."
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          ></textarea>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Owner</label>
          <input
            v-model="newRisk.owner"
            type="text"
            placeholder="e.g. Lead Architect"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div class="flex justify-end space-x-2 pt-4 border-t border-slate-100">
          <button
            type="button"
            @click="showCreateRiskModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 transition-colors shadow-xs"
          >
            Save Risk
          </button>
        </div>
      </form>
    </Modal>

    <!-- Create Issue Modal -->
    <Modal
      :isOpen="showCreateIssueModal"
      title="Report Active Issue"
      subtitle="Log a realized incident affecting software progress"
      maxWidth="md"
      @close="showCreateIssueModal = false"
    >
      <form @submit.prevent="createIssue" class="space-y-4 text-xs">
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Target System</label>
          <select
            v-model="newIssue.system_id"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
          >
            <option v-for="sys in systems" :key="sys.id" :value="sys.id">
              {{ sys.name }}
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Issue Title</label>
          <input
            v-model="newIssue.title"
            type="text"
            required
            placeholder="e.g. Memory Leak in Ingestion Pipeline"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Severity</label>
            <select
              v-model="newIssue.severity"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Critical">Critical</option>
              <option value="High">High</option>
              <option value="Medium">Medium</option>
              <option value="Low">Low</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Assignee</label>
            <input
              v-model="newIssue.owner"
              type="text"
              placeholder="e.g. Budi Santoso"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Description</label>
          <textarea
            v-model="newIssue.description"
            rows="3"
            placeholder="Reproduction steps, impact, and initial symptoms..."
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          ></textarea>
        </div>

        <div class="flex justify-end space-x-2 pt-4 border-t border-slate-100">
          <button
            type="button"
            @click="showCreateIssueModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 transition-colors shadow-xs"
          >
            Log Issue
          </button>
        </div>
      </form>
    </Modal>
  </div>
</template>

<script>
import AppIcon from '../components/common/AppIcon.vue';
import Modal from '../components/common/Modal.vue';
import api from '@/api/client';

export default {
  name: 'RisksIssuesView',
  components: { AppIcon, Modal },
  data() {
    return {
      activeSection: 'risks',
      risks: [],
      issues: [],
      systems: [],
      riskCounts: {},
      showCreateRiskModal: false,
      showCreateIssueModal: false,
      newRisk: {
        system_id: 'sys-01',
        title: '',
        impact: 'High',
        probability: 'Medium',
        severity: 'High',
        mitigation: '',
        owner: 'Lead Architect',
      },
      newIssue: {
        system_id: 'sys-01',
        title: '',
        description: '',
        severity: 'High',
        owner: 'Budi Santoso',
      },
    };
  },
  mounted() {
    this.fetchSystems();
    this.fetchRisks();
    this.fetchIssues();
  },
  methods: {
    async fetchSystems() {
      try {
        const res = await api.get('/systems');
        this.systems = res.data || [];
      } catch (e) {
        console.error('Failed to load systems', e);
      }
    },
    async fetchRisks() {
      try {
        const res = await api.get('/risks');
        this.risks = res.data.risks || [];
        this.riskCounts = res.data.counts || {};
      } catch (e) {
        console.error('Failed to load risks', e);
      }
    },
    async fetchIssues() {
      try {
        const res = await api.get('/issues');
        this.issues = res.data.issues || [];
      } catch (e) {
        console.error('Failed to load issues', e);
      }
    },
    getSeverityClass(s) {
      if (s === 'Critical') return 'bg-rose-100 text-rose-700 border border-rose-200';
      if (s === 'High') return 'bg-amber-100 text-amber-700 border border-amber-200';
      if (s === 'Medium') return 'bg-blue-100 text-blue-700 border border-blue-200';
      return 'bg-slate-100 text-slate-700 border border-slate-200';
    },
    getIssueStatusClass(status) {
      if (status === 'OPEN') return 'bg-rose-50 text-rose-700 border border-rose-200';
      if (status === 'IN PROGRESS') return 'bg-amber-50 text-amber-700 border border-amber-200';
      if (status === 'RESOLVED' || status === 'CLOSED') return 'bg-emerald-50 text-emerald-700 border border-emerald-200';
      return 'bg-slate-100 text-slate-700 border border-slate-200';
    },
    async resolveIssue(iss) {
      try {
        await api.put(`/issues/${iss.id}/status`, {
          status: 'RESOLVED',
          resolution: 'Resolved by engineer team following remediation deployment.',
        });
        this.fetchIssues();
      } catch (e) {
        console.error('Failed to resolve issue', e);
      }
    },
    async createRisk() {
      try {
        await api.post('/risks', this.newRisk);
        this.showCreateRiskModal = false;
        this.fetchRisks();
      } catch (e) {
        console.error('Failed to create risk', e);
      }
    },
    async createIssue() {
      try {
        await api.post('/issues', this.newIssue);
        this.showCreateIssueModal = false;
        this.fetchIssues();
      } catch (e) {
        console.error('Failed to create issue', e);
      }
    },
  },
};
</script>
