<template>
  <aside
    :class="[
      'h-screen sticky top-0 flex flex-col bg-white border-r border-slate-200/80 transition-all duration-300 z-30 shrink-0 select-none',
      isCollapsed ? 'w-20' : 'w-64'
    ]"
  >
    <!-- Brand / Header -->
    <div class="h-16 flex items-center px-4 border-b border-slate-100 justify-between">
      <div v-if="!isCollapsed" class="flex items-center space-x-3 overflow-hidden">
        <div class="w-9 h-9 rounded-xl bg-blue-600 flex items-center justify-center text-white font-bold shadow-md shadow-blue-500/20 shrink-0">
          CC
        </div>
        <div class="truncate">
          <h1 class="text-sm font-bold tracking-tight text-slate-900 leading-tight">CONTROL CENTER</h1>
          <p class="text-[10px] text-slate-500 font-medium truncate">Digital Transformation</p>
        </div>
      </div>
      <div v-else class="w-full flex justify-center">
        <div class="w-9 h-9 rounded-xl bg-blue-600 flex items-center justify-center text-white font-bold shadow-md shadow-blue-500/20">
          CC
        </div>
      </div>

      <!-- Collapse button -->
      <button
        type="button"
        @click="toggleCollapse"
        class="hidden lg:flex p-1.5 rounded-lg text-slate-400 hover:text-slate-600 hover:bg-slate-100 transition-colors"
        :title="isCollapsed ? 'Expand Sidebar' : 'Collapse Sidebar'"
      >
        <AppIcon :name="isCollapsed ? 'chevron-right' : 'chevron-left'" size="16" />
      </button>
    </div>

    <!-- Navigation Links -->
    <div class="flex-1 overflow-y-auto py-4 px-3 space-y-1">
      <div v-if="!isCollapsed" class="px-3 pb-2 text-[10px] font-bold uppercase tracking-wider text-slate-400">
        Portfolio & Core
      </div>

      <router-link
        v-for="item in coreNavigation"
        :key="item.to"
        :to="item.to"
        v-slot="{ href, navigate, isActive }"
        custom
      >
        <a
          :href="href"
          @click="navigate"
          :class="[
            'flex items-center rounded-xl px-3 py-2 text-xs font-medium transition-all group relative',
            isActive
              ? 'bg-blue-50 text-blue-600 font-semibold shadow-xs'
              : 'text-slate-600 hover:bg-slate-50 hover:text-slate-900'
          ]"
          :title="isCollapsed ? item.label : ''"
        >
          <AppIcon
            :name="item.icon"
            size="18"
            :className="isActive ? 'text-blue-600' : 'text-slate-400 group-hover:text-slate-600'"
          />
          <span v-if="!isCollapsed" class="ml-3 truncate flex-1">{{ item.label }}</span>
          <span
            v-if="!isCollapsed && item.badge"
            :class="[
              'ml-auto text-[10px] font-semibold px-2 py-0.5 rounded-full',
              isActive ? 'bg-blue-100 text-blue-700' : 'bg-slate-100 text-slate-600'
            ]"
          >
            {{ item.badge }}
          </span>
        </a>
      </router-link>

      <!-- Operations / Management -->
      <div v-if="!isCollapsed" class="pt-5 px-3 pb-2 text-[10px] font-bold uppercase tracking-wider text-slate-400">
        Delivery & Operations
      </div>

      <router-link
        v-for="item in deliveryNavigation"
        :key="item.to"
        :to="item.to"
        v-slot="{ href, navigate, isActive }"
        custom
      >
        <a
          :href="href"
          @click="navigate"
          :class="[
            'flex items-center rounded-xl px-3 py-2 text-xs font-medium transition-all group relative',
            isActive
              ? 'bg-blue-50 text-blue-600 font-semibold shadow-xs'
              : 'text-slate-600 hover:bg-slate-50 hover:text-slate-900'
          ]"
          :title="isCollapsed ? item.label : ''"
        >
          <AppIcon
            :name="item.icon"
            size="18"
            :className="isActive ? 'text-blue-600' : 'text-slate-400 group-hover:text-slate-600'"
          />
          <span v-if="!isCollapsed" class="ml-3 truncate flex-1">{{ item.label }}</span>
          <span
            v-if="!isCollapsed && item.badge"
            :class="[
              'ml-auto text-[10px] font-semibold px-2 py-0.5 rounded-full',
              item.badgeVariant === 'danger' ? 'bg-rose-100 text-rose-700' : 'bg-slate-100 text-slate-600'
            ]"
          >
            {{ item.badge }}
          </span>
        </a>
      </router-link>

      <!-- Special Presentations -->
      <div v-if="!isCollapsed" class="pt-5 px-3 pb-2 text-[10px] font-bold uppercase tracking-wider text-slate-400">
        Executive & Pitch
      </div>

      <router-link
        v-for="item in specialNavigation"
        :key="item.to"
        :to="item.to"
        v-slot="{ href, navigate, isActive }"
        custom
      >
        <a
          :href="href"
          @click="navigate"
          :class="[
            'flex items-center rounded-xl px-3 py-2 text-xs font-medium transition-all group relative',
            item.highlight
              ? 'bg-gradient-to-r from-blue-600 to-indigo-600 text-white font-semibold shadow-sm hover:from-blue-700 hover:to-indigo-700'
              : isActive
              ? 'bg-blue-50 text-blue-600 font-semibold shadow-xs'
              : 'text-slate-600 hover:bg-slate-50 hover:text-slate-900'
          ]"
          :title="isCollapsed ? item.label : ''"
        >
          <AppIcon
            :name="item.icon"
            size="18"
            :className="item.highlight ? 'text-white' : isActive ? 'text-blue-600' : 'text-slate-400 group-hover:text-slate-600'"
          />
          <span v-if="!isCollapsed" class="ml-3 truncate flex-1">{{ item.label }}</span>
        </a>
      </router-link>
    </div>

    <!-- Bottom Organization Tagline -->
    <div v-if="!isCollapsed" class="p-3 border-t border-slate-100 bg-slate-50/50 text-center">
      <p class="text-[11px] font-semibold text-slate-700">Digital Transformation</p>
      <p class="text-[10px] text-slate-400">One Dashboard for Every System</p>
    </div>
  </aside>
</template>

<script>
import AppIcon from '../common/AppIcon.vue';
import api from '@/api/client';

export default {
  name: 'AppSidebar',
  components: { AppIcon },
  data() {
    return {
      isCollapsed: false,
      stats: null,
      specialNavigation: [
        { label: 'Presentation Mode', to: '/presentation', icon: 'presentation', highlight: true },
        { label: 'Customer View', to: '/customer', icon: 'customer' },
      ],
    };
  },
  computed: {
    coreNavigation() {
      const systemsCount = this.stats ? this.stats.total_systems : null;
      const tasksCount = this.stats ? this.stats.total_tasks : null;
      const milestonesCount = this.stats ? (this.stats.total_milestones ?? this.stats.upcoming_milestones) : null;

      return [
        { label: 'Dashboard', to: '/', icon: 'dashboard' },
        { label: 'Systems', to: '/systems', icon: 'systems', badge: systemsCount !== null ? String(systemsCount) : '' },
        { label: 'Tasks (Kanban)', to: '/tasks', icon: 'tasks', badge: tasksCount !== null ? String(tasksCount) : '' },
        { label: 'Milestones', to: '/milestones', icon: 'milestones', badge: milestonesCount !== null ? String(milestonesCount) : '' },
        { label: 'Roadmap', to: '/roadmap', icon: 'roadmap' },
      ];
    },
    deliveryNavigation() {
      const criticalCount = this.stats ? ((this.stats.critical_issues || 0) + (this.stats.critical_risks || 0)) : null;
      const releasesCount = this.stats ? this.stats.total_releases : null;
      const documentsCount = this.stats ? this.stats.total_documents : null;

      return [
        {
          label: 'Risks & Issues',
          to: '/risks-issues',
          icon: 'risks',
          badge: criticalCount !== null && criticalCount > 0 ? `${criticalCount} Critical` : (criticalCount === 0 ? '0' : ''),
          badgeVariant: criticalCount > 0 ? 'danger' : '',
        },
        { label: 'Team Workload', to: '/team', icon: 'team' },
        { label: 'Releases', to: '/releases', icon: 'releases', badge: releasesCount !== null && releasesCount > 0 ? String(releasesCount) : '' },
        { label: 'Documents', to: '/documents', icon: 'documents', badge: documentsCount !== null && documentsCount > 0 ? String(documentsCount) : '' },
        { label: 'Reports & Export', to: '/reports', icon: 'reports' },
      ];
    },
  },
  mounted() {
    this.fetchStats();
    window.addEventListener('stats-updated', this.fetchStats);
  },
  beforeDestroy() {
    window.removeEventListener('stats-updated', this.fetchStats);
  },
  watch: {
    '$route'() {
      this.fetchStats();
    },
  },
  methods: {
    toggleCollapse() {
      this.isCollapsed = !this.isCollapsed;
      this.$emit('toggle-collapse', this.isCollapsed);
    },
    async fetchStats() {
      try {
        const res = await api.get('/dashboard/stats');
        this.stats = res.data;
      } catch (e) {
        console.error('Failed to load sidebar stats', e);
      }
    },
  },
};
</script>
