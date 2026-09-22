<template>
  <div class="space-y-6 animate-in fade-in duration-200">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <h2 class="text-xl font-bold text-slate-900">Engineering & Product Team Workload</h2>
        <p class="text-xs text-slate-500 mt-0.5">Capacity tracking, active task load distribution, and burnout prevention</p>
      </div>
      <div class="flex items-center space-x-2 text-xs">
        <span class="inline-flex items-center px-2.5 py-1 rounded-full bg-amber-50 text-amber-700 border border-amber-200 font-semibold">
          ● Alert: >80% Workload is considered Overloaded
        </span>
      </div>
    </div>

    <!-- Team Cards Grid (Section 17) -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <div
        v-for="member in team"
        :key="member.id"
        class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card hover:shadow-card-hover transition-all flex flex-col justify-between"
      >
        <div>
          <!-- Member Info Header -->
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center space-x-3">
              <img
                :src="member.avatar"
                :alt="member.name"
                class="w-11 h-11 rounded-full object-cover ring-2 ring-slate-100"
              />
              <div>
                <h3 class="text-sm font-bold text-slate-900 leading-snug">{{ member.name }}</h3>
                <span class="text-xs text-slate-500 font-medium">{{ member.role }}</span>
              </div>
            </div>

            <span class="text-[10px] font-semibold bg-slate-100 text-slate-600 px-2 py-0.5 rounded-full">
              {{ member.team }}
            </span>
          </div>

          <!-- Current Project Assignment -->
          <div class="bg-slate-50 p-2.5 rounded-xl border border-slate-100 text-xs mb-4">
            <span class="text-[10px] uppercase font-bold text-slate-400 block mb-0.5">Current Focus</span>
            <span class="font-semibold text-slate-800">{{ member.current_project }}</span>
          </div>

          <!-- Workload Capacity Bar (Section 17) -->
          <div class="space-y-1.5">
            <div class="flex justify-between items-center text-xs">
              <span class="font-semibold text-slate-600">Workload Capacity</span>
              <span
                :class="[
                  'font-black text-sm',
                  member.workload >= 80 ? 'text-rose-600' : member.workload >= 70 ? 'text-amber-600' : 'text-slate-800'
                ]"
              >
                {{ member.workload }}%
              </span>
            </div>

            <div class="w-full bg-slate-100 rounded-full h-2.5 overflow-hidden">
              <div
                :class="[
                  'h-full rounded-full transition-all duration-500',
                  member.workload >= 80 ? 'bg-rose-500' : member.workload >= 70 ? 'bg-amber-500' : 'bg-blue-600'
                ]"
                :style="{ width: `${member.workload}%` }"
              ></div>
            </div>
          </div>
        </div>

        <!-- Metrics Footer: Active vs Completed Tasks -->
        <div class="grid grid-cols-2 gap-2 mt-5 pt-3 border-t border-slate-100 text-center text-xs">
          <div class="bg-slate-50/70 py-1.5 rounded-lg">
            <span class="text-[10px] text-slate-400 block font-medium">Active Tasks</span>
            <span class="font-bold text-slate-900">{{ member.active_tasks }}</span>
          </div>
          <div class="bg-slate-50/70 py-1.5 rounded-lg">
            <span class="text-[10px] text-slate-400 block font-medium">Completed</span>
            <span class="font-bold text-emerald-600">{{ member.completed_tasks }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import api from '@/api/client';

export default {
  name: 'TeamView',
  data() {
    return {
      team: [],
    };
  },
  mounted() {
    this.fetchTeam();
  },
  methods: {
    async fetchTeam() {
      try {
        const res = await api.get('/team');
        this.team = res.data || [];
      } catch (e) {
        console.error('Failed to load team members', e);
      }
    },
  },
};
</script>
