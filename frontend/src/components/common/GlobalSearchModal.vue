<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 overflow-y-auto" role="dialog" aria-modal="true">
    <div class="fixed inset-0 bg-slate-900/40 backdrop-blur-sm transition-opacity" @click="close"></div>

    <div class="flex min-h-full items-start justify-center p-4 pt-16 sm:p-6 sm:pt-24 text-center">
      <div class="relative transform overflow-hidden rounded-2xl bg-white text-left shadow-2xl transition-all sm:max-w-xl w-full border border-slate-200">
        <!-- Search Input -->
        <div class="relative flex items-center border-b border-slate-100 px-4 py-3.5">
          <AppIcon name="search" size="20" className="text-slate-400 mr-3 shrink-0" />
          <input
            ref="searchInput"
            v-model="query"
            type="text"
            placeholder="Search systems, modules, tasks, milestones, risks... (Type to filter)"
            class="w-full bg-transparent text-sm text-slate-800 placeholder-slate-400 focus:outline-none"
            @keydown.esc="close"
          />
          <span class="text-[10px] font-mono text-slate-400 bg-slate-100 px-1.5 py-0.5 rounded border border-slate-200">ESC</span>
        </div>

        <!-- Search Results List -->
        <div class="max-h-96 overflow-y-auto p-2 divide-y divide-slate-50">
          <div v-if="filteredResults.length === 0" class="py-12 text-center text-xs text-slate-400">
            No matching items found for "{{ query }}"
          </div>

          <div v-for="item in filteredResults" :key="item.type + item.id" class="p-1">
            <button
              class="w-full flex items-center justify-between p-2.5 rounded-lg hover:bg-slate-50 transition-colors text-left group"
              @click="selectItem(item)"
            >
              <div class="flex items-center space-x-3">
                <div :class="['w-7 h-7 rounded-md flex items-center justify-center text-xs font-semibold', getBadgeClass(item.type)]">
                  {{ item.type[0].toUpperCase() }}
                </div>
                <div>
                  <div class="text-sm font-medium text-slate-800 group-hover:text-blue-600">
                    {{ item.title }}
                  </div>
                  <div class="text-xs text-slate-400">
                    {{ item.subtitle }}
                  </div>
                </div>
              </div>
              <span class="text-xs text-slate-400 group-hover:text-blue-600 flex items-center">
                {{ item.type }}
                <AppIcon name="chevron-right" size="14" className="ml-1" />
              </span>
            </button>
          </div>
        </div>

        <!-- Quick actions hint -->
        <div class="border-t border-slate-100 bg-slate-50/70 px-4 py-2 flex items-center justify-between text-[11px] text-slate-400">
          <span>Pro tip: Press <kbd class="font-mono bg-white px-1 py-0.5 rounded border">Ctrl + K</kbd> anywhere</span>
          <span>Digital Transformation Control Center</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import AppIcon from './AppIcon.vue';
import api from '@/api/client';

export default {
  name: 'GlobalSearchModal',
  components: { AppIcon },
  props: {
    isOpen: { type: Boolean, default: false },
  },
  data() {
    return {
      query: '',
      systems: [],
      tasks: [],
      milestones: [],
    };
  },
  computed: {
    allItems() {
      const items = [];
      this.systems.forEach((s) => {
        items.push({
          type: 'system',
          id: s.id,
          title: `${s.code} - ${s.name}`,
          subtitle: `${s.category} • ${s.progress}% Progress • ${s.status}`,
          link: `/systems/${s.id}`,
        });
      });
      this.tasks.forEach((t) => {
        items.push({
          type: 'task',
          id: t.id,
          title: t.title,
          subtitle: `${t.priority} Priority • ${t.status} • ${t.owner || 'Unassigned'}`,
          link: '/tasks',
        });
      });
      this.milestones.forEach((m) => {
        items.push({
          type: 'milestone',
          id: m.id,
          title: m.name,
          subtitle: `Due: ${m.target_date} • ${m.status}`,
          link: '/milestones',
        });
      });
      return items;
    },
    filteredResults() {
      if (!this.query.trim()) return this.allItems.slice(0, 10);
      const q = this.query.toLowerCase();
      return this.allItems
        .filter(
          (item) =>
            item.title.toLowerCase().includes(q) ||
            item.subtitle.toLowerCase().includes(q) ||
            item.type.toLowerCase().includes(q)
        )
        .slice(0, 15);
    },
  },
  watch: {
    isOpen(val) {
      if (val) {
        this.fetchData();
        this.$nextTick(() => {
          if (this.$refs.searchInput) {
            this.$refs.searchInput.focus();
          }
        });
      } else {
        this.query = '';
      }
    },
  },
  methods: {
    async fetchData() {
      try {
        const [sysRes, taskRes, mlsRes] = await Promise.all([
          api.get('/systems'),
          api.get('/tasks'),
          api.get('/milestones'),
        ]);
        this.systems = sysRes.data || [];
        this.tasks = taskRes.data || [];
        this.milestones = mlsRes.data || [];
      } catch (e) {
        console.error('Search preload failed', e);
      }
    },
    selectItem(item) {
      this.close();
      if (this.$route.path !== item.link) {
        this.$router.push(item.link);
      }
    },
    close() {
      this.$emit('close');
    },
    getBadgeClass(type) {
      if (type === 'system') return 'bg-blue-100 text-blue-700';
      if (type === 'task') return 'bg-indigo-100 text-indigo-700';
      if (type === 'milestone') return 'bg-emerald-100 text-emerald-700';
      return 'bg-slate-100 text-slate-700';
    },
  },
};
</script>
