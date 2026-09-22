<template>
  <div class="space-y-6 animate-in fade-in duration-200">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <h2 class="text-xl font-bold text-slate-900">Release Management & Deployment</h2>
        <p class="text-xs text-slate-500 mt-0.5">Staged delivery progression: Development &rarr; QA &rarr; UAT &rarr; Approved &rarr; Production</p>
      </div>

      <div class="flex items-center space-x-2">
        <button
          v-if="releases && releases.length > 0"
          type="button"
          @click="showDeleteAllModal = true"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-rose-50 border border-rose-200 text-rose-700 hover:bg-rose-100 transition-colors cursor-pointer shadow-2xs"
          title="Delete All Releases"
        >
          <AppIcon name="trash" size="14" className="mr-1.5" />
          Delete All
        </button>
        <button
          type="button"
          @click="showCreateModal = true"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 shadow-sm transition-colors cursor-pointer"
        >
          <AppIcon name="plus" size="14" className="mr-1.5" />
          Draft Release
        </button>
      </div>
    </div>

    <!-- Pipeline Stages Header Bar (Section 18) -->
    <div class="bg-white border border-slate-200/80 rounded-2xl p-4 shadow-card overflow-x-auto">
      <div class="flex items-center justify-between min-w-[700px] text-xs font-bold text-slate-700">
        <div class="flex-1 text-center py-2 px-3 rounded-xl bg-slate-100/70 border border-slate-200/60">
          <span class="text-[10px] text-slate-400 block font-normal">Stage 1</span>
          1. Development
        </div>
        <div class="px-2 text-slate-300">&rarr;</div>
        <div class="flex-1 text-center py-2 px-3 rounded-xl bg-blue-50/70 border border-blue-100 text-blue-900">
          <span class="text-[10px] text-blue-400 block font-normal">Stage 2</span>
          2. QA Automation
        </div>
        <div class="px-2 text-slate-300">&rarr;</div>
        <div class="flex-1 text-center py-2 px-3 rounded-xl bg-purple-50/70 border border-purple-100 text-purple-900">
          <span class="text-[10px] text-purple-400 block font-normal">Stage 3</span>
          3. UAT Testing
        </div>
        <div class="px-2 text-slate-300">&rarr;</div>
        <div class="flex-1 text-center py-2 px-3 rounded-xl bg-teal-50/70 border border-teal-100 text-teal-900">
          <span class="text-[10px] text-teal-400 block font-normal">Stage 4</span>
          4. Approved
        </div>
        <div class="px-2 text-slate-300">&rarr;</div>
        <div class="flex-1 text-center py-2 px-3 rounded-xl bg-emerald-50/70 border border-emerald-100 text-emerald-900">
          <span class="text-[10px] text-emerald-500 block font-normal">Stage 5</span>
          5. Production Live
        </div>
      </div>
    </div>

    <!-- Releases List -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <div
        v-for="rel in releases"
        :key="rel.id"
        class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card hover:shadow-card-hover transition-all relative group"
      >
        <div class="flex items-center justify-between mb-3">
          <div class="flex items-center space-x-2">
            <span class="font-mono text-sm font-bold text-blue-700 bg-blue-50 px-2.5 py-1 rounded-lg border border-blue-100">
              {{ rel.version }}
            </span>
            <span class="text-xs font-bold text-slate-700">{{ rel.system_name }}</span>
          </div>

          <div class="flex items-center space-x-2">
            <span :class="['text-xs font-bold px-3 py-1 rounded-full border', getStageBadge(rel.stage)]">
              ● {{ rel.stage }}
            </span>
            <button
              type="button"
              class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
              title="Delete Release"
              @click.stop="openDeleteModal(rel)"
            >
              <AppIcon name="trash" size="14" />
            </button>
          </div>
        </div>

        <div class="space-y-2 text-xs">
          <div class="bg-slate-50 p-2.5 rounded-xl border border-slate-100">
            <span class="text-[10px] uppercase font-bold text-slate-400 block mb-0.5">Features Delivered</span>
            <p class="text-slate-800 leading-relaxed">{{ rel.features }}</p>
          </div>

          <div v-if="rel.bug_fixes" class="bg-slate-50 p-2.5 rounded-xl border border-slate-100">
            <span class="text-[10px] uppercase font-bold text-slate-400 block mb-0.5">Bug Fixes</span>
            <p class="text-slate-600 leading-relaxed">{{ rel.bug_fixes }}</p>
          </div>
        </div>

        <!-- Release metadata & promote action -->
        <div class="mt-4 pt-3 border-t border-slate-100 flex items-center justify-between text-[11px] text-slate-500">
          <div>
            <span>Target: <strong class="text-slate-800">{{ rel.release_date }}</strong></span>
            <span class="mx-1.5">•</span>
            <span>Env: <strong class="text-slate-800">{{ rel.environment }}</strong></span>
          </div>

          <button
            v-if="rel.stage !== 'Production'"
            type="button"
            @click="promoteRelease(rel)"
            class="font-semibold text-blue-600 hover:text-blue-800 bg-blue-50 hover:bg-blue-100 px-2.5 py-1 rounded-lg transition-colors cursor-pointer"
          >
            Promote Next Stage &rarr;
          </button>
          <span v-else class="text-emerald-600 font-bold">
            Live in Production ✓
          </span>
        </div>
      </div>

      <div
        v-if="!releases || releases.length === 0"
        class="col-span-1 md:col-span-2 p-12 text-center text-xs text-slate-400 bg-white border border-slate-200/80 rounded-2xl shadow-card"
      >
        No releases scheduled yet. Click "Draft Release" to create a new release plan.
      </div>
    </div>

    <!-- Create Release Modal -->
    <Modal
      :isOpen="showCreateModal"
      title="Create New Release Plan"
      subtitle="Define release version and target deployment environment"
      maxWidth="md"
      @close="showCreateModal = false"
    >
      <form @submit.prevent="createRelease" class="space-y-4 text-xs">
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Target System</label>
          <select
            v-model="newRelease.system_id"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
          >
            <option v-for="sys in systems" :key="sys.id" :value="sys.id">
              {{ sys.name }}
            </option>
          </select>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Version</label>
            <input
              v-model="newRelease.version"
              type="text"
              required
              placeholder="e.g. v1.1.0"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Target Date</label>
            <input
              v-model="newRelease.release_date"
              type="date"
              required
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Included Features</label>
          <textarea
            v-model="newRelease.features"
            rows="3"
            placeholder="List key modules and features in this release..."
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          ></textarea>
        </div>

        <div class="flex justify-end space-x-2 pt-4 border-t border-slate-100">
          <button
            type="button"
            @click="showCreateModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 transition-colors shadow-xs cursor-pointer"
          >
            Schedule Release
          </button>
        </div>
      </form>
    </Modal>

    <!-- Delete ALL Releases Modal -->
    <Modal
      :isOpen="showDeleteAllModal"
      title="Delete ALL Releases"
      maxWidth="md"
      @close="showDeleteAllModal = false"
    >
      <div class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-200 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-200 text-rose-700 flex items-center justify-center font-black text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-black text-rose-900 text-sm">Hapus Seluruh Rilis & Deployment Plan?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Semua <strong class="font-bold">{{ releases.length }} release plan</strong> beserta data pelacakan deployment pipeline akan <strong>dihapus permanen</strong>.
            </p>
          </div>
        </div>

        <div class="bg-slate-50 border border-slate-100 rounded-xl p-3 text-slate-600 space-y-1">
          <p class="font-semibold text-slate-700">Rincian:</p>
          <p>Total {{ releases.length }} rilis versi akan dihapus dari seluruh sistem.</p>
        </div>

        <div class="flex justify-end space-x-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="showDeleteAllModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="confirmDeleteAll"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 transition-colors shadow-xs cursor-pointer"
          >
            Hapus Semua Release
          </button>
        </div>
      </div>
    </Modal>

    <!-- Delete Single Release Modal -->
    <Modal
      :isOpen="showDeleteModal"
      title="Delete Release Confirmation"
      maxWidth="md"
      @close="showDeleteModal = false"
    >
      <div v-if="deleteRel" class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-100 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-100 text-rose-600 flex items-center justify-center font-bold text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-bold text-rose-900 text-sm">Hapus Release {{ deleteRel.version }}?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Release version <strong class="font-bold">{{ deleteRel.version }}</strong> untuk sistem <strong class="font-bold">{{ deleteRel.system_name }}</strong> akan dihapus permanen.
            </p>
          </div>
        </div>

        <div class="bg-slate-50 p-3 rounded-xl border border-slate-100 space-y-1 text-slate-600">
          <div class="flex justify-between">
            <span class="text-slate-400">Versi:</span>
            <span class="font-mono font-bold text-slate-800">{{ deleteRel.version }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Target Sistem:</span>
            <span class="font-semibold text-slate-800">{{ deleteRel.system_name }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Current Stage:</span>
            <span class="font-semibold text-slate-800">{{ deleteRel.stage }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Target Tanggal:</span>
            <span class="font-semibold text-slate-800">{{ deleteRel.release_date }}</span>
          </div>
        </div>

        <div class="flex justify-end space-x-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="showDeleteModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="confirmDeleteRelease"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 transition-colors shadow-xs cursor-pointer"
          >
            Hapus Release
          </button>
        </div>
      </div>
    </Modal>
  </div>
</template>

<script>
import AppIcon from '../components/common/AppIcon.vue';
import Modal from '../components/common/Modal.vue';
import api from '@/api/client';

export default {
  name: 'ReleasesView',
  components: { AppIcon, Modal },
  data() {
    return {
      releases: [],
      systems: [],
      showCreateModal: false,
      showDeleteAllModal: false,
      showDeleteModal: false,
      deleteRel: null,
      newRelease: {
        system_id: 'sys-01',
        version: '',
        release_date: '2026-10-15',
        features: '',
        stage: 'Development',
        environment: 'Staging Cluster',
      },
    };
  },
  mounted() {
    this.fetchSystems();
    this.fetchReleases();
  },
  methods: {
    async fetchSystems() {
      try {
        const res = await api.get('/systems');
        this.systems = res.data || [];
        if (this.systems.length > 0 && !this.newRelease.system_id) {
          this.newRelease.system_id = this.systems[0].id;
        }
      } catch (e) {
        console.error('Failed to load systems', e);
      }
    },
    async fetchReleases() {
      try {
        const res = await api.get('/releases');
        this.releases = res.data || [];
        window.dispatchEvent(new CustomEvent('stats-updated'));
      } catch (e) {
        console.error('Failed to load releases', e);
      }
    },
    getStageBadge(stage) {
      if (stage === 'Production') return 'bg-emerald-50 text-emerald-700 border-emerald-200';
      if (stage === 'Approved') return 'bg-teal-50 text-teal-700 border-teal-200';
      if (stage === 'UAT') return 'bg-purple-50 text-purple-700 border-purple-200';
      if (stage === 'QA') return 'bg-blue-50 text-blue-700 border-blue-200';
      return 'bg-slate-100 text-slate-700 border-slate-200';
    },
    async promoteRelease(rel) {
      const order = ['Development', 'QA', 'UAT', 'Approved', 'Production'];
      const currentIdx = order.indexOf(rel.stage);
      if (currentIdx >= 0 && currentIdx < order.length - 1) {
        const nextStage = order[currentIdx + 1];
        try {
          await api.put(`/releases/${rel.id}/stage`, { stage: nextStage });
          rel.stage = nextStage;
        } catch (e) {
          console.error('Failed to promote release', e);
        }
      }
    },
    async createRelease() {
      try {
        await api.post('/releases', this.newRelease);
        this.showCreateModal = false;
        this.fetchReleases();
        this.newRelease = {
          system_id: this.systems[0] ? this.systems[0].id : 'sys-01',
          version: '',
          release_date: '2026-10-15',
          features: '',
          stage: 'Development',
          environment: 'Staging Cluster',
        };
      } catch (e) {
        console.error('Failed to create release', e);
        alert('Failed to create release: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },

    // Delete Single Release
    openDeleteModal(rel) {
      this.deleteRel = rel;
      this.showDeleteModal = true;
    },
    async confirmDeleteRelease() {
      if (!this.deleteRel) return;
      try {
        try {
          await api.delete(`/releases/${this.deleteRel.id}`);
        } catch (e) {
          await api.post(`/releases/${this.deleteRel.id}/delete`);
        }
        this.showDeleteModal = false;
        this.deleteRel = null;
        await this.fetchReleases();
      } catch (e) {
        console.error('Failed to delete release', e);
        alert('Gagal menghapus release: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },

    // Delete All Releases
    async confirmDeleteAll() {
      try {
        try {
          await api.delete('/releases/delete-all');
        } catch (e) {
          await api.post('/releases/delete-all');
        }
        this.showDeleteAllModal = false;
        await this.fetchReleases();
      } catch (e) {
        console.error('Failed to delete all releases', e);
        alert('Gagal menghapus semua releases: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },
  },
};
</script>
