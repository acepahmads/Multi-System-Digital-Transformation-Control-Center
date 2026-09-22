<template>
  <div class="space-y-8 animate-in fade-in duration-200">
    <!-- Header Greeting & Tagline (Section 31) -->
    <div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
      <div>
        <div class="flex items-center space-x-2">
          <span class="w-2.5 h-2.5 rounded-full bg-emerald-500 animate-pulse"></span>
          <span class="text-xs font-semibold uppercase tracking-wider text-slate-500">Live Central Telemetry</span>
        </div>
        <h2 class="text-2xl font-extrabold tracking-tight text-slate-900 mt-1">
          Digital Transformation Control Center
        </h2>
        <p class="text-xs text-slate-500 mt-0.5">
          One Dashboard to Monitor Every Digital System • High-Level Enterprise Oversight
        </p>
      </div>

      <!-- Quick Action Pills -->
      <div class="flex items-center space-x-2">
        <router-link
          to="/presentation"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 shadow-sm transition-all"
        >
          <AppIcon name="presentation" size="14" className="mr-1.5" />
          Executive Slide Deck
        </router-link>
        <router-link
          to="/customer"
          class="inline-flex items-center px-3 py-2 rounded-xl text-xs font-semibold bg-white border border-slate-200 text-slate-700 hover:bg-slate-50 shadow-xs transition-all"
        >
          <AppIcon name="customer" size="14" className="mr-1.5 text-slate-400" />
          Client View
        </router-link>
      </div>
    </div>

    <!-- 1. Portfolio Overview Cards (Section 5 & 31) -->
    <div class="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-3">
      <KpiCard
        title="Total Systems"
        :value="stats.total_systems || 8"
        icon="systems"
        iconBgClass="bg-blue-50"
        iconColorClass="text-blue-600"
        subtext="Portfolios"
      />
      <KpiCard
        title="Active Projects"
        :value="stats.active_projects || 6"
        icon="projects"
        iconBgClass="bg-indigo-50"
        iconColorClass="text-indigo-600"
        subtext="Underway"
      />
      <KpiCard
        title="Total Tasks"
        :value="stats.total_tasks || 10"
        icon="tasks"
        iconBgClass="bg-slate-100"
        iconColorClass="text-slate-700"
        subtext="Work units"
      />
      <KpiCard
        title="Completed"
        :value="stats.completed_tasks || 2"
        icon="check"
        iconBgClass="bg-emerald-50"
        iconColorClass="text-emerald-600"
        subtext="Verified"
      />
      <KpiCard
        title="Overall Progress"
        :value="`${Math.round(stats.overall_progress || 62)}%`"
        icon="bar-chart"
        iconBgClass="bg-blue-50"
        iconColorClass="text-blue-600"
        subtext="Weighted average"
      />
      <KpiCard
        title="Critical Issues"
        :value="stats.critical_issues || 1"
        icon="risks"
        iconBgClass="bg-rose-50"
        iconColorClass="text-rose-600"
        subtext="Requires triage"
        subtextClass="text-rose-600 font-semibold"
      />
      <KpiCard
        title="At Risk Projects"
        :value="stats.at_risk_projects || 1"
        icon="alert-triangle"
        iconBgClass="bg-amber-50"
        iconColorClass="text-amber-600"
        subtext="Schedule risk"
        subtextClass="text-amber-600 font-semibold"
      />
      <KpiCard
        title="Milestones"
        :value="stats.upcoming_milestones || 8"
        icon="milestones"
        iconBgClass="bg-teal-50"
        iconColorClass="text-teal-600"
        subtext="Upcoming"
      />
    </div>

    <!-- 2. Project Health Summary Bar (Section 14 & 31) -->
    <div class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card">
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2 mb-3">
        <h3 class="text-sm font-bold text-slate-900 flex items-center">
          <AppIcon name="dashboard" size="16" className="mr-2 text-slate-400" />
          Portfolio Health Distribution
        </h3>
        <span class="text-xs text-slate-500">
          {{ stats.total_systems || 8 }} Total Software & Hardware Systems Evaluated
        </span>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div class="flex items-center justify-between p-3 rounded-xl bg-emerald-50/70 border border-emerald-100">
          <div class="flex items-center space-x-2.5">
            <span class="w-2.5 h-2.5 rounded-full bg-emerald-500"></span>
            <div>
              <span class="text-xs font-bold text-emerald-800">ON TRACK</span>
              <p class="text-[11px] text-emerald-600">Meeting all delivery milestones</p>
            </div>
          </div>
          <span class="text-xl font-extrabold text-emerald-800">{{ stats.health_on_track || 6 }}</span>
        </div>

        <div class="flex items-center justify-between p-3 rounded-xl bg-amber-50/70 border border-amber-100">
          <div class="flex items-center space-x-2.5">
            <span class="w-2.5 h-2.5 rounded-full bg-amber-500"></span>
            <div>
              <span class="text-xs font-bold text-amber-800">AT RISK</span>
              <p class="text-[11px] text-amber-600">Timeline / dependency pressure</p>
            </div>
          </div>
          <span class="text-xl font-extrabold text-amber-800">{{ stats.health_at_risk || 1 }}</span>
        </div>

        <div class="flex items-center justify-between p-3 rounded-xl bg-rose-50/70 border border-rose-100">
          <div class="flex items-center space-x-2.5">
            <span class="w-2.5 h-2.5 rounded-full bg-rose-500"></span>
            <div>
              <span class="text-xs font-bold text-rose-800">BLOCKED</span>
              <p class="text-[11px] text-rose-600">Hard blocker stopping progress</p>
            </div>
          </div>
          <span class="text-xl font-extrabold text-rose-800">{{ stats.health_blocked || 1 }}</span>
        </div>
      </div>
    </div>

    <!-- 3. System Portfolio Cards Grid (Section 6 & 23) -->
    <div>
      <div class="flex items-center justify-between mb-4">
        <div>
          <h3 class="text-base font-bold text-slate-900">System Portfolio</h3>
          <p class="text-xs text-slate-500">Monitor all digital systems, active modules, and delivery progress</p>
        </div>
        <router-link
          to="/systems"
          class="text-xs font-semibold text-blue-600 hover:text-blue-800 flex items-center transition-colors"
        >
          View All Systems <AppIcon name="chevron-right" size="14" className="ml-1" />
        </router-link>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <SystemCard
          v-for="sys in systems"
          :key="sys.id"
          :system="sys"
          @select="navigateToSystem(sys)"
        />
      </div>
    </div>

    <!-- 4. Two-column row: Milestones & Recent Activities (Section 12 & 31) -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Current Milestones -->
      <div class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-sm font-bold text-slate-900 flex items-center">
            <AppIcon name="milestones" size="16" className="mr-2 text-slate-400" />
            Upcoming Milestones
          </h3>
          <router-link to="/milestones" class="text-xs font-semibold text-blue-600 hover:underline">
            View All
          </router-link>
        </div>

        <div class="space-y-3">
          <div
            v-for="mls in milestones"
            :key="mls.id"
            class="p-3 rounded-xl bg-slate-50/70 border border-slate-100 flex items-center justify-between hover:bg-slate-50 transition-colors"
          >
            <div class="flex items-center space-x-3">
              <div class="w-8 h-8 rounded-lg bg-blue-50 text-blue-600 flex items-center justify-center text-xs font-bold shrink-0">
                <AppIcon name="flag" size="14" />
              </div>
              <div>
                <h4 class="text-xs font-bold text-slate-900 leading-snug">{{ mls.name }}</h4>
                <p class="text-[11px] text-slate-500">{{ mls.related_system }}</p>
              </div>
            </div>

            <div class="text-right">
              <span class="text-xs font-semibold text-slate-800 block">{{ mls.target_date }}</span>
              <span class="text-[10px] font-medium text-blue-600">{{ mls.status }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Recent Activity Feed (Section 31) -->
      <div class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-sm font-bold text-slate-900 flex items-center">
            <AppIcon name="clock" size="16" className="mr-2 text-slate-400" />
            Recent Activity
          </h3>
          <span class="text-xs text-slate-400">Live stream</span>
        </div>

        <div class="space-y-3">
          <div
            v-for="act in recentActivities"
            :key="act.id"
            class="flex items-start space-x-3 text-xs p-2.5 rounded-lg hover:bg-slate-50 transition-colors"
          >
            <div class="w-2 h-2 rounded-full bg-blue-500 mt-1.5 shrink-0"></div>
            <div class="flex-1">
              <div class="flex items-center justify-between">
                <span class="font-bold text-slate-800">{{ act.title }}</span>
                <span class="text-[10px] text-slate-400">{{ act.timestamp }}</span>
              </div>
              <p class="text-slate-500 text-[11px] mt-0.5">{{ act.description }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import AppIcon from '../components/common/AppIcon.vue';
import KpiCard from '../components/common/KpiCard.vue';
import SystemCard from '../components/systems/SystemCard.vue';
import api from '@/api/client';

export default {
  name: 'DashboardView',
  components: { AppIcon, KpiCard, SystemCard },
  data() {
    return {
      stats: {},
      systems: [],
      milestones: [],
      recentActivities: [],
    };
  },
  mounted() {
    this.fetchOverview();
  },
  methods: {
    async fetchOverview() {
      try {
        const res = await api.get('/dashboard/overview');
        const data = res.data || {};
        this.stats = data.stats || {};
        this.systems = data.systems || [];
        this.milestones = data.milestones || [];
        this.recentActivities = data.recent_activity || [];
      } catch (e) {
        console.error('Failed to load dashboard overview', e);
      }
    },
    navigateToSystem(sys) {
      this.$router.push(`/systems/${sys.id}`);
    },
  },
};
</script>
