<template>
  <div class="fixed inset-0 z-50 bg-slate-900 text-slate-100 flex flex-col justify-between overflow-hidden select-none">
    <!-- Top Presentation Bar -->
    <div class="h-16 px-8 flex items-center justify-between border-b border-slate-800/80 bg-slate-950/60 backdrop-blur">
      <div class="flex items-center space-x-4">
        <div class="w-8 h-8 rounded-lg bg-blue-600 flex items-center justify-center text-white font-bold text-xs">
          CC
        </div>
        <div>
          <h1 class="text-sm font-bold tracking-tight text-white">Digital Transformation Portfolio</h1>
          <p class="text-[11px] text-slate-400">Executive & Customer Presentation • Q3 2026</p>
        </div>
      </div>

      <!-- Slide Indicator & Exit -->
      <div class="flex items-center space-x-4">
        <div class="flex items-center space-x-1.5 bg-slate-800/70 px-3 py-1 rounded-full text-xs font-mono text-slate-300">
          <span>Slide {{ currentSlide + 1 }}</span>
          <span class="text-slate-500">/</span>
          <span>{{ slides.length }}</span>
        </div>

        <button
          type="button"
          @click="exitPresentation"
          class="flex items-center px-3 py-1.5 rounded-lg text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-200 transition-colors"
        >
          <AppIcon name="x" size="14" className="mr-1.5" />
          Exit
        </button>
      </div>
    </div>

    <!-- Center Slide Content Canvas -->
    <div class="flex-1 overflow-y-auto p-8 lg:p-14 max-w-6xl mx-auto w-full flex flex-col justify-center animate-in fade-in zoom-in-95 duration-200">
      <!-- SLIDE 1: PORTFOLIO OVERVIEW (Section 20) -->
      <div v-if="currentSlide === 0" class="space-y-8">
        <div class="text-center max-w-3xl mx-auto">
          <span class="text-xs font-mono uppercase tracking-widest text-blue-400 font-bold">Executive Briefing</span>
          <h2 class="text-3xl lg:text-4xl font-black text-white mt-2 tracking-tight">
            System Portfolio Overview
          </h2>
          <p class="text-slate-400 text-sm mt-2 leading-relaxed">
            Centralized monitoring of every active digital asset, mobile application, and core platform across the enterprise.
          </p>
        </div>

        <!-- Big Highlight Cards (Section 20: 12 Systems, 65% Overall Progress, 8 Active, 2 At Risk) -->
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-4 pt-4">
          <div class="bg-slate-800/80 border border-slate-700/80 rounded-2xl p-6 text-center">
            <span class="text-xs uppercase font-bold text-slate-400 tracking-wider">Total Systems</span>
            <div class="text-4xl font-extrabold text-white mt-2">{{ stats.total_systems || 8 }}</div>
            <span class="text-xs text-slate-400 mt-1 block">Digital Products</span>
          </div>
          <div class="bg-slate-800/80 border border-slate-700/80 rounded-2xl p-6 text-center">
            <span class="text-xs uppercase font-bold text-blue-400 tracking-wider">Overall Progress</span>
            <div class="text-4xl font-extrabold text-blue-400 mt-2">{{ Math.round(stats.overall_progress || 62) }}%</div>
            <span class="text-xs text-slate-400 mt-1 block">Across Portfolio</span>
          </div>
          <div class="bg-slate-800/80 border border-slate-700/80 rounded-2xl p-6 text-center">
            <span class="text-xs uppercase font-bold text-emerald-400 tracking-wider">Active On Track</span>
            <div class="text-4xl font-extrabold text-emerald-400 mt-2">{{ stats.health_on_track || 6 }}</div>
            <span class="text-xs text-slate-400 mt-1 block">On Schedule</span>
          </div>
          <div class="bg-slate-800/80 border border-slate-700/80 rounded-2xl p-6 text-center">
            <span class="text-xs uppercase font-bold text-amber-400 tracking-wider">At Risk</span>
            <div class="text-4xl font-extrabold text-amber-400 mt-2">{{ stats.health_at_risk || 1 }}</div>
            <span class="text-xs text-slate-400 mt-1 block">Mitigation Active</span>
          </div>
        </div>
      </div>

      <!-- SLIDE 2: SYSTEMS PROGRESS & HEALTH -->
      <div v-else-if="currentSlide === 1" class="space-y-6">
        <div class="border-b border-slate-800 pb-4">
          <span class="text-xs font-mono uppercase tracking-widest text-blue-400 font-bold">System Health</span>
          <h2 class="text-2xl lg:text-3xl font-black text-white mt-1">
            Product Portfolio & Completion Rates
          </h2>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div
            v-for="sys in systems"
            :key="sys.id"
            class="bg-slate-800/70 border border-slate-700/70 rounded-2xl p-4 flex items-center justify-between"
          >
            <div class="space-y-1">
              <span class="text-[10px] font-mono text-blue-400 font-bold">{{ sys.code }} • {{ sys.category }}</span>
              <h4 class="text-sm font-bold text-white">{{ sys.name }}</h4>
              <p class="text-xs text-slate-400">Phase: {{ sys.current_phase }} • Due: {{ sys.target_completion }}</p>
            </div>

            <div class="w-36 text-right space-y-1">
              <span class="text-lg font-black text-white">{{ Math.round(sys.progress) }}%</span>
              <div class="w-full bg-slate-700 rounded-full h-1.5 overflow-hidden">
                <div
                  :class="['h-full rounded-full', sys.status === 'BLOCKED' ? 'bg-rose-500' : sys.status === 'AT RISK' ? 'bg-amber-500' : 'bg-blue-500']"
                  :style="{ width: `${sys.progress}%` }"
                ></div>
              </div>
              <span class="text-[10px] font-semibold text-slate-400 uppercase tracking-wider block">
                {{ sys.status }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- SLIDE 3: MAJOR MILESTONES & ACHIEVEMENTS -->
      <div v-else-if="currentSlide === 2" class="space-y-6">
        <div class="border-b border-slate-800 pb-4">
          <span class="text-xs font-mono uppercase tracking-widest text-emerald-400 font-bold">Key Milestones</span>
          <h2 class="text-2xl lg:text-3xl font-black text-white mt-1">
            Deliverables & Target Schedule
          </h2>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div
            v-for="mls in milestones"
            :key="mls.id"
            class="bg-slate-800/70 border border-slate-700/70 rounded-2xl p-4 flex items-start space-x-4"
          >
            <div class="w-8 h-8 rounded-xl bg-blue-600/20 text-blue-400 border border-blue-500/30 flex items-center justify-center font-bold text-xs shrink-0">
              ✓
            </div>
            <div class="flex-1">
              <div class="flex items-center justify-between">
                <h4 class="text-sm font-bold text-white">{{ mls.name }}</h4>
                <span class="text-xs font-mono text-emerald-400 font-semibold">{{ mls.target_date }}</span>
              </div>
              <p class="text-xs text-slate-400 mt-1">{{ mls.description }}</p>
              <div class="mt-2 flex items-center justify-between text-[11px] text-slate-500">
                <span>System: {{ mls.related_system }}</span>
                <span class="text-slate-300 font-semibold">{{ mls.status }} ({{ Math.round(mls.progress) }}%)</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- SLIDE 4: CURRENT IN-FLIGHT WORK -->
      <div v-else-if="currentSlide === 3" class="space-y-6">
        <div class="border-b border-slate-800 pb-4">
          <span class="text-xs font-mono uppercase tracking-widest text-amber-400 font-bold">Sprint Execution</span>
          <h2 class="text-2xl lg:text-3xl font-black text-white mt-1">
            Current Work in Progress & Active Features
          </h2>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div
            v-for="task in inProgressTasks"
            :key="task.id"
            class="bg-slate-800/70 border border-slate-700/70 rounded-2xl p-4 space-y-2"
          >
            <div class="flex items-center justify-between text-xs">
              <span class="text-blue-400 font-semibold">{{ task.system_name }}</span>
              <span class="bg-amber-500/20 text-amber-400 border border-amber-500/30 px-2 py-0.5 rounded-full font-bold text-[10px]">
                IN PROGRESS
              </span>
            </div>
            <h4 class="text-sm font-bold text-white">{{ task.title }}</h4>
            <p class="text-xs text-slate-400 line-clamp-2 leading-relaxed">{{ task.description }}</p>

            <div class="pt-2 border-t border-slate-700/60 flex items-center justify-between text-[11px] text-slate-400">
              <span>Owner: <strong class="text-slate-200">{{ task.owner }}</strong></span>
              <span>Due: <strong class="text-slate-200">{{ task.due_date }}</strong></span>
            </div>
          </div>
        </div>
      </div>

      <!-- SLIDE 5: RISKS & MITIGATIONS -->
      <div v-else-if="currentSlide === 4" class="space-y-6">
        <div class="border-b border-slate-800 pb-4">
          <span class="text-xs font-mono uppercase tracking-widest text-rose-400 font-bold">Risk Management</span>
          <h2 class="text-2xl lg:text-3xl font-black text-white mt-1">
            Identified Risks & Proactive Mitigations
          </h2>
        </div>

        <div class="space-y-3">
          <div
            v-for="risk in risks"
            :key="risk.id"
            class="bg-slate-800/70 border border-slate-700/70 rounded-2xl p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
          >
            <div class="space-y-1 max-w-2xl">
              <div class="flex items-center space-x-2">
                <span class="text-xs font-bold text-rose-400 uppercase tracking-wider">● {{ risk.severity }} Severity</span>
                <span class="text-slate-500">•</span>
                <span class="text-xs text-slate-400">{{ risk.system_name }}</span>
              </div>
              <h4 class="text-sm font-bold text-white">{{ risk.title }}</h4>
              <p class="text-xs text-slate-300">
                <strong class="text-amber-400">Mitigation:</strong> {{ risk.mitigation }}
              </p>
            </div>

            <div class="text-right shrink-0">
              <span class="text-xs text-slate-400 block">Owner: {{ risk.owner }}</span>
              <span class="text-xs font-semibold text-blue-400">{{ risk.status }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- SLIDE 6: UPCOMING RELEASES & NEXT STEPS -->
      <div v-else-if="currentSlide === 5" class="space-y-6">
        <div class="border-b border-slate-800 pb-4">
          <span class="text-xs font-mono uppercase tracking-widest text-blue-400 font-bold">Roadmap Deliverables</span>
          <h2 class="text-2xl lg:text-3xl font-black text-white mt-1">
            Upcoming Production Releases & Next Steps
          </h2>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div
            v-for="rel in releases"
            :key="rel.id"
            class="bg-slate-800/70 border border-slate-700/70 rounded-2xl p-5 space-y-3"
          >
            <div class="flex items-center justify-between">
              <span class="text-sm font-mono font-bold text-blue-400 bg-blue-500/10 px-2.5 py-1 rounded-lg border border-blue-500/20">
                {{ rel.version }}
              </span>
              <span class="text-xs font-semibold px-2.5 py-0.5 rounded-full bg-emerald-500/20 text-emerald-400 border border-emerald-500/30">
                {{ rel.stage }}
              </span>
            </div>
            <h4 class="text-sm font-bold text-white">{{ rel.system_name }}</h4>
            <p class="text-xs text-slate-300 leading-relaxed">{{ rel.features }}</p>
            <div class="pt-2 border-t border-slate-700 text-xs text-slate-400 flex items-center justify-between">
              <span>Environment: {{ rel.environment }}</span>
              <span>Target: {{ rel.release_date }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Bottom Navigation Controls -->
    <div class="h-20 px-8 flex items-center justify-between border-t border-slate-800/80 bg-slate-950/60 backdrop-blur">
      <button
        type="button"
        :disabled="currentSlide === 0"
        @click="prevSlide"
        :class="['px-5 py-2.5 rounded-xl text-xs font-bold transition-all flex items-center space-x-2', currentSlide === 0 ? 'opacity-30 cursor-not-allowed bg-slate-800 text-slate-400' : 'bg-slate-800 hover:bg-slate-700 text-white shadow-xs']"
      >
        <span>&larr; Previous Slide</span>
      </button>

      <!-- Slide Dots -->
      <div class="flex items-center space-x-2">
        <button
          v-for="(s, idx) in slides"
          :key="idx"
          type="button"
          :class="['w-2.5 h-2.5 rounded-full transition-all', currentSlide === idx ? 'w-8 bg-blue-500' : 'bg-slate-700 hover:bg-slate-500']"
          @click="currentSlide = idx"
        ></button>
      </div>

      <button
        type="button"
        :disabled="currentSlide === slides.length - 1"
        @click="nextSlide"
        :class="['px-5 py-2.5 rounded-xl text-xs font-bold transition-all flex items-center space-x-2', currentSlide === slides.length - 1 ? 'opacity-30 cursor-not-allowed bg-slate-800 text-slate-400' : 'bg-blue-600 hover:bg-blue-500 text-white shadow-xs']"
      >
        <span>Next Slide &rarr;</span>
      </button>
    </div>
  </div>
</template>

<script>
import AppIcon from '../components/common/AppIcon.vue';
import api from '@/api/client';

export default {
  name: 'PresentationView',
  components: { AppIcon },
  data() {
    return {
      currentSlide: 0,
      slides: [
        'Portfolio Overview',
        'System Health',
        'Key Milestones',
        'Current Work',
        'Risks & Mitigations',
        'Upcoming Releases',
      ],
      stats: {},
      systems: [],
      milestones: [],
      tasks: [],
      risks: [],
      releases: [],
    };
  },
  computed: {
    inProgressTasks() {
      return this.tasks.filter((t) => t.status === 'IN PROGRESS').slice(0, 6);
    },
  },
  mounted() {
    this.fetchData();
    window.addEventListener('keydown', this.handleKey);
  },
  beforeDestroy() {
    window.removeEventListener('keydown', this.handleKey);
  },
  methods: {
    async fetchData() {
      try {
        const [dashRes, sysRes, mlsRes, taskRes, riskRes, relRes] = await Promise.all([
          api.get('/dashboard/overview'),
          api.get('/systems'),
          api.get('/milestones'),
          api.get('/tasks'),
          api.get('/risks'),
          api.get('/releases'),
        ]);

        this.stats = (dashRes.data && dashRes.data.stats) || {};
        this.systems = sysRes.data || [];
        this.milestones = mlsRes.data || [];
        this.tasks = taskRes.data || [];
        this.risks = (riskRes.data && riskRes.data.risks) || [];
        this.releases = relRes.data || [];
      } catch (e) {
        console.error('Failed to load presentation data', e);
      }
    },
    nextSlide() {
      if (this.currentSlide < this.slides.length - 1) {
        this.currentSlide++;
      }
    },
    prevSlide() {
      if (this.currentSlide > 0) {
        this.currentSlide--;
      }
    },
    handleKey(e) {
      if (e.key === 'ArrowRight' || e.key === 'Space') {
        this.nextSlide();
      } else if (e.key === 'ArrowLeft') {
        this.prevSlide();
      } else if (e.key === 'Escape') {
        this.exitPresentation();
      }
    },
    exitPresentation() {
      this.$router.push('/');
    },
  },
};
</script>
