<template>
  <div class="space-y-6 animate-in fade-in duration-200 max-w-5xl mx-auto">
    <!-- Header with System Switcher -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <span class="text-xs font-bold text-blue-600 uppercase tracking-wider block">Customer Executive Portal</span>
        <h2 class="text-2xl font-bold text-slate-900 mt-0.5">Product Delivery Transparency</h2>
        <p class="text-xs text-slate-500">Simplified, high-level milestone & release tracking without internal engineering noise</p>
      </div>

      <div class="flex items-center space-x-2">
        <label class="text-xs font-semibold text-slate-500">Select System:</label>
        <select
          v-model="selectedSystemId"
          @change="onSystemChange"
          class="bg-white border border-slate-200 rounded-xl px-3 py-1.5 text-xs font-bold text-slate-800 shadow-2xs focus:outline-none focus:border-blue-500 cursor-pointer"
        >
          <option v-for="sys in systems" :key="sys.id" :value="sys.id">
            {{ sys.name }}
          </option>
        </select>
      </div>
    </div>

    <!-- Active System Summary (Section 26) -->
    <div v-if="activeSystem" class="bg-white border border-slate-200/80 rounded-3xl p-8 shadow-card space-y-6">
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-4 pb-6 border-b border-slate-100">
        <div>
          <span class="text-xs font-mono font-bold text-slate-400 uppercase tracking-widest block mb-1">
            PROJECT: {{ activeSystem.code }}
          </span>
          <h1 class="text-3xl font-extrabold text-slate-900 tracking-tight">{{ activeSystem.name }}</h1>
          <p class="text-xs text-slate-500 mt-1 max-w-2xl leading-relaxed">{{ activeSystem.description }}</p>
        </div>

        <div class="text-right shrink-0">
          <span class="text-xs text-slate-400 block font-medium mb-1">Project Health</span>
          <HealthBadge :status="activeSystem.status" />
        </div>
      </div>

      <!-- High-level Progress Meter -->
      <div class="bg-slate-50/80 rounded-2xl p-6 border border-slate-100 space-y-3">
        <div class="flex justify-between items-center text-sm">
          <span class="font-bold text-slate-700">Overall Delivery Progress</span>
          <span class="text-3xl font-black text-slate-900">{{ Math.round(activeSystem.progress) }}%</span>
        </div>
        <ProgressBar :progress="activeSystem.progress" :showLabel="false" size="lg" />
      </div>

      <!-- High-Level Customer Metrics Grid (Exact match to Section 26) -->
      <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3 text-center">
        <div class="bg-slate-50 p-4 rounded-xl border border-slate-100">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-1">Status</span>
          <span class="text-xs font-bold text-emerald-600 block">{{ activeSystem.status }}</span>
        </div>

        <div class="bg-slate-50 p-4 rounded-xl border border-slate-100">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-1">Completed Modules</span>
          <span class="text-xs font-bold text-slate-800 block">
            {{ completedModulesCount }} / {{ activeSystem.modules ? activeSystem.modules.length : 8 }}
          </span>
        </div>

        <div class="bg-slate-50 p-4 rounded-xl border border-slate-100">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-1">Current Phase</span>
          <span class="text-xs font-bold text-slate-800 block">{{ activeSystem.current_phase }}</span>
        </div>

        <div class="bg-slate-50 p-4 rounded-xl border border-slate-100">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-1">Next Milestone</span>
          <span class="text-xs font-bold text-blue-600 truncate block" :title="activeSystem.current_milestone">
            {{ activeSystem.current_milestone || 'UAT' }}
          </span>
        </div>

        <div class="bg-slate-50 p-4 rounded-xl border border-slate-100">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-1">Target Release</span>
          <span class="text-xs font-bold text-slate-800 block">{{ activeSystem.target_completion }}</span>
        </div>

        <div class="bg-slate-50 p-4 rounded-xl border border-slate-100">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-1">Open Issues</span>
          <span class="text-xs font-bold text-slate-800 block">{{ activeSystem.issues ? activeSystem.issues.length : 1 }}</span>
        </div>
      </div>

      <!-- Customer-Friendly Milestone Checklist -->
      <div class="pt-4">
        <h3 class="text-sm font-bold text-slate-900 mb-3">Key Milestone Deliverables</h3>
        <div class="space-y-2">
          <div
            v-for="mls in (activeSystem.milestones || []).slice(0, 5)"
            :key="mls.id"
            class="flex items-center justify-between p-3 rounded-xl bg-slate-50 border border-slate-100 text-xs"
          >
            <div class="flex items-center space-x-3">
              <span :class="['w-5 h-5 rounded-full flex items-center justify-center text-[10px] font-bold text-white', mls.status === 'Completed' ? 'bg-emerald-500' : 'bg-slate-300']">
                ✓
              </span>
              <span class="font-bold text-slate-800">{{ mls.name }}</span>
            </div>
            <div class="flex items-center space-x-3">
              <span class="text-slate-400 font-medium">Target: {{ mls.target_date }}</span>
              <span :class="['font-semibold px-2 py-0.5 rounded-full text-[10px]', mls.status === 'Completed' ? 'bg-emerald-100 text-emerald-700' : 'bg-blue-100 text-blue-700']">
                {{ mls.status }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import HealthBadge from '../components/common/HealthBadge.vue';
import ProgressBar from '../components/common/ProgressBar.vue';
import api from '@/api/client';

export default {
  name: 'CustomerView',
  components: { HealthBadge, ProgressBar },
  data() {
    return {
      systems: [],
      selectedSystemId: 'sys-01',
      activeSystem: null,
    };
  },
  computed: {
    completedModulesCount() {
      if (!this.activeSystem || !this.activeSystem.modules) return 0;
      return this.activeSystem.modules.filter((m) => m.progress === 100).length;
    },
  },
  mounted() {
    this.fetchSystems();
  },
  methods: {
    async fetchSystems() {
      try {
        const res = await api.get('/systems');
        this.systems = res.data || [];
        if (this.systems.length > 0) {
          this.selectedSystemId = this.systems[0].id;
          this.fetchActiveSystem();
        }
      } catch (e) {
        console.error('Failed to load systems', e);
      }
    },
    async fetchActiveSystem() {
      try {
        const res = await api.get(`/systems/${this.selectedSystemId}`);
        this.activeSystem = res.data;
      } catch (e) {
        console.error('Failed to load active system', e);
      }
    },
    onSystemChange() {
      this.fetchActiveSystem();
    },
  },
};
</script>
