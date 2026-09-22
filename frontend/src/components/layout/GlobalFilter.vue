<template>
  <div class="bg-white border border-slate-200/80 rounded-xl p-3 shadow-card mb-6 flex flex-wrap items-center justify-between gap-3">
    <div class="flex flex-wrap items-center gap-2.5">
      <span class="text-xs font-semibold text-slate-500 flex items-center mr-1">
        <AppIcon name="filter" size="14" className="mr-1 text-slate-400" />
        Filter:
      </span>

      <!-- System Selector -->
      <select
        v-model="filters.system"
        @change="emitFilter"
        class="bg-slate-50 border border-slate-200 text-xs text-slate-700 font-medium rounded-lg px-2.5 py-1.5 focus:outline-none focus:border-blue-500 cursor-pointer"
      >
        <option value="all">All Systems (8)</option>
        <option v-for="sys in systems" :key="sys.id" :value="sys.id">
          {{ sys.code }} - {{ sys.name }}
        </option>
      </select>

      <!-- Status Selector -->
      <select
        v-if="showStatus"
        v-model="filters.status"
        @change="emitFilter"
        class="bg-slate-50 border border-slate-200 text-xs text-slate-700 font-medium rounded-lg px-2.5 py-1.5 focus:outline-none focus:border-blue-500 cursor-pointer"
      >
        <option value="all">All Statuses</option>
        <option value="ON TRACK">On Track</option>
        <option value="AT RISK">At Risk</option>
        <option value="BLOCKED">Blocked</option>
        <option value="IN PROGRESS">In Progress</option>
        <option value="DONE">Done</option>
      </select>

      <!-- Priority Selector -->
      <select
        v-if="showPriority"
        v-model="filters.priority"
        @change="emitFilter"
        class="bg-slate-50 border border-slate-200 text-xs text-slate-700 font-medium rounded-lg px-2.5 py-1.5 focus:outline-none focus:border-blue-500 cursor-pointer"
      >
        <option value="all">All Priorities</option>
        <option value="Urgent">Urgent</option>
        <option value="High">High</option>
        <option value="Medium">Medium</option>
        <option value="Low">Low</option>
      </select>

      <!-- Reset button -->
      <button
        v-if="isFiltered"
        type="button"
        @click="resetFilters"
        class="text-xs text-blue-600 hover:text-blue-800 font-medium px-2 py-1 transition-colors"
      >
        Reset Filters
      </button>
    </div>

    <!-- Right Side: Slot for Actions (e.g. Export, Add New, View Toggle) -->
    <div class="flex items-center space-x-2">
      <slot name="actions"></slot>
    </div>
  </div>
</template>

<script>
import AppIcon from '../common/AppIcon.vue';
import api from '@/api/client';

export default {
  name: 'GlobalFilter',
  components: { AppIcon },
  props: {
    showStatus: { type: Boolean, default: true },
    showPriority: { type: Boolean, default: true },
  },
  data() {
    return {
      systems: [],
      filters: {
        system: 'all',
        status: 'all',
        priority: 'all',
      },
    };
  },
  computed: {
    isFiltered() {
      return (
        this.filters.system !== 'all' ||
        this.filters.status !== 'all' ||
        this.filters.priority !== 'all'
      );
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
      } catch (e) {
        console.error('Failed to load systems for filter', e);
      }
    },
    emitFilter() {
      this.$emit('filter-change', { ...this.filters });
    },
    resetFilters() {
      this.filters = {
        system: 'all',
        status: 'all',
        priority: 'all',
      };
      this.emitFilter();
    },
  },
};
</script>
