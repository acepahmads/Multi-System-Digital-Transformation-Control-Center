<template>
  <div class="space-y-6 animate-in fade-in duration-200">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <h2 class="text-xl font-bold text-slate-900">Document Management & Architecture Hub</h2>
        <p class="text-xs text-slate-500 mt-0.5">Central repository for Architecture, BRD, PRD, UI/UX, API specs, and DB designs</p>
      </div>

      <div class="flex items-center space-x-2">
        <button
          v-if="documents && documents.length > 0"
          type="button"
          @click="showDeleteAllModal = true"
          class="inline-flex items-center px-3.5 py-2 rounded-xl text-xs font-semibold bg-rose-50 border border-rose-200 text-rose-700 hover:bg-rose-100 transition-colors cursor-pointer shadow-2xs"
          title="Delete All Documents"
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
          Add Document
        </button>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="bg-white border border-slate-200/80 rounded-2xl p-4 shadow-card flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-3 text-xs">
        <span class="font-semibold text-slate-500">Document Type:</span>
        <select
          v-model="selectedType"
          @change="fetchDocuments"
          class="bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 text-slate-800 font-medium focus:outline-none focus:border-blue-500 cursor-pointer"
        >
          <option value="all">All Document Types</option>
          <option value="Architecture">Architecture</option>
          <option value="PRD">PRD</option>
          <option value="BRD">BRD</option>
          <option value="API">API Documentation</option>
          <option value="Database">Database Design</option>
          <option value="UI/UX">UI/UX Design</option>
          <option value="Test">Test Report & UAT</option>
        </select>
      </div>

      <div class="text-xs text-slate-500">
        Total <strong class="text-slate-900">{{ documents.length }}</strong> Enterprise Specs
      </div>
    </div>

    <!-- Documents Grid (Section 19) -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <div
        v-for="doc in documents"
        :key="doc.id"
        class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card hover:shadow-card-hover transition-all flex flex-col justify-between relative group"
      >
        <div>
          <div class="flex items-center justify-between mb-2">
            <span class="text-[10px] uppercase font-bold px-2 py-0.5 rounded-full bg-blue-50 text-blue-700 border border-blue-100">
              {{ doc.type }}
            </span>
            <div class="flex items-center space-x-2">
              <span class="text-xs font-mono text-slate-400">v{{ doc.version }}</span>
              <button
                type="button"
                class="p-1 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
                title="Delete Document"
                @click.stop="openDeleteModal(doc)"
              >
                <AppIcon name="trash" size="14" />
              </button>
            </div>
          </div>

          <span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block mb-1">
            {{ doc.system_name }}
          </span>

          <h3 class="text-sm font-bold text-slate-900 leading-snug mb-2">{{ doc.title }}</h3>
          <p class="text-xs text-slate-500 leading-relaxed line-clamp-3 mb-4">{{ doc.summary }}</p>
        </div>

        <div class="pt-3 border-t border-slate-100 flex items-center justify-between text-[11px] text-slate-400">
          <span>Author: <strong class="text-slate-700">{{ doc.author }}</strong></span>
          <a
            v-if="doc.url"
            :href="doc.url"
            target="_blank"
            class="text-blue-600 font-semibold hover:underline flex items-center"
          >
            Read Spec <AppIcon name="external-link" size="12" className="ml-1" />
          </a>
        </div>
      </div>

      <div
        v-if="!documents || documents.length === 0"
        class="col-span-1 md:col-span-2 lg:col-span-3 p-12 text-center text-xs text-slate-400 bg-white border border-slate-200/80 rounded-2xl shadow-card"
      >
        No enterprise architecture documents registered yet. Click "Add Document" to register specifications.
      </div>
    </div>

    <!-- Add Document Modal -->
    <Modal
      :isOpen="showCreateModal"
      title="Upload / Register Document"
      subtitle="Link product specification or architecture design to a system"
      maxWidth="md"
      @close="showCreateModal = false"
    >
      <form @submit.prevent="createDocument" class="space-y-4 text-xs">
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Target System</label>
          <select
            v-model="newDoc.system_id"
            required
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
          >
            <option v-for="sys in systems" :key="sys.id" :value="sys.id">
              {{ sys.name }}
            </option>
          </select>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Document Title</label>
          <input
            v-model="newDoc.title"
            type="text"
            required
            placeholder="e.g. Microservice Telemetry Specification"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Type</label>
            <select
              v-model="newDoc.type"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Architecture">Architecture</option>
              <option value="PRD">PRD</option>
              <option value="BRD">BRD</option>
              <option value="API">API Documentation</option>
              <option value="Database">Database Design</option>
              <option value="UI/UX">UI/UX Design</option>
              <option value="Test">Test Report</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Version</label>
            <input
              v-model="newDoc.version"
              type="text"
              placeholder="1.0"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Author</label>
          <input
            v-model="newDoc.author"
            type="text"
            placeholder="e.g. Arya Wijaya (CTO)"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Document Link / URL</label>
          <input
            v-model="newDoc.url"
            type="url"
            placeholder="https://docs.cbigroup.com/..."
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Summary</label>
          <textarea
            v-model="newDoc.summary"
            rows="3"
            placeholder="Key architecture principles, diagrams, or requirements outlined..."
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
            Register Doc
          </button>
        </div>
      </form>
    </Modal>

    <!-- Delete ALL Documents Modal -->
    <Modal
      :isOpen="showDeleteAllModal"
      title="Delete ALL Documents"
      maxWidth="md"
      @close="showDeleteAllModal = false"
    >
      <div class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-200 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-200 text-rose-700 flex items-center justify-center font-black text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-black text-rose-900 text-sm">Hapus Seluruh Dokumen Spesifikasi & Arsitektur?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Semua <strong class="font-bold">{{ documents.length }} dokumen arsitektur dan spesifikasi</strong> pada repository akan <strong>dihapus permanen</strong>.
            </p>
          </div>
        </div>

        <div class="bg-slate-50 border border-slate-100 rounded-xl p-3 text-slate-600 space-y-1">
          <p class="font-semibold text-slate-700">Rincian:</p>
          <p>Total {{ documents.length }} dokumen PRD, BRD, API docs, dan Architecture Specs akan dihapus.</p>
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
            Hapus Semua Dokumen
          </button>
        </div>
      </div>
    </Modal>

    <!-- Delete Single Document Modal -->
    <Modal
      :isOpen="showDeleteModal"
      title="Delete Document Confirmation"
      maxWidth="md"
      @close="showDeleteModal = false"
    >
      <div v-if="deleteDoc" class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-100 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-100 text-rose-600 flex items-center justify-center font-bold text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-bold text-rose-900 text-sm">Hapus Dokumen {{ deleteDoc.title }}?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Dokumen tipe <strong class="font-bold">{{ deleteDoc.type }} (v{{ deleteDoc.version }})</strong> untuk sistem <strong class="font-bold">{{ deleteDoc.system_name }}</strong> akan dihapus permanen.
            </p>
          </div>
        </div>

        <div class="bg-slate-50 p-3 rounded-xl border border-slate-100 space-y-1 text-slate-600">
          <div class="flex justify-between">
            <span class="text-slate-400">Judul:</span>
            <span class="font-bold text-slate-800">{{ deleteDoc.title }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Target Sistem:</span>
            <span class="font-semibold text-slate-800">{{ deleteDoc.system_name }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Tipe / Versi:</span>
            <span class="font-semibold text-slate-800">{{ deleteDoc.type }} v{{ deleteDoc.version }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Author:</span>
            <span class="font-semibold text-slate-800">{{ deleteDoc.author }}</span>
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
            @click="confirmDeleteDocument"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 transition-colors shadow-xs cursor-pointer"
          >
            Hapus Dokumen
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
  name: 'DocumentsView',
  components: { AppIcon, Modal },
  data() {
    return {
      documents: [],
      systems: [],
      selectedType: 'all',
      showCreateModal: false,
      showDeleteAllModal: false,
      showDeleteModal: false,
      deleteDoc: null,
      newDoc: {
        system_id: 'sys-01',
        title: '',
        type: 'Architecture',
        version: '1.0',
        author: 'Lead Architect',
        url: '',
        summary: '',
      },
    };
  },
  mounted() {
    this.fetchSystems();
    this.fetchDocuments();
  },
  methods: {
    async fetchSystems() {
      try {
        const res = await api.get('/systems');
        this.systems = res.data || [];
        if (this.systems.length > 0 && !this.newDoc.system_id) {
          this.newDoc.system_id = this.systems[0].id;
        }
      } catch (e) {
        console.error('Failed to load systems', e);
      }
    },
    async fetchDocuments() {
      try {
        const params = {};
        if (this.selectedType !== 'all') params.type = this.selectedType;
        const res = await api.get('/documents', { params });
        this.documents = res.data || [];
        window.dispatchEvent(new CustomEvent('stats-updated'));
      } catch (e) {
        console.error('Failed to load documents', e);
      }
    },
    async createDocument() {
      try {
        await api.post('/documents', this.newDoc);
        this.showCreateModal = false;
        this.fetchDocuments();
        this.newDoc = {
          system_id: this.systems[0] ? this.systems[0].id : 'sys-01',
          title: '',
          type: 'Architecture',
          version: '1.0',
          author: 'Lead Architect',
          url: '',
          summary: '',
        };
      } catch (e) {
        console.error('Failed to create document', e);
        alert('Failed to create document: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },

    // Delete Single Document
    openDeleteModal(doc) {
      this.deleteDoc = doc;
      this.showDeleteModal = true;
    },
    async confirmDeleteDocument() {
      if (!this.deleteDoc) return;
      try {
        try {
          await api.delete(`/documents/${this.deleteDoc.id}`);
        } catch (e) {
          await api.post(`/documents/${this.deleteDoc.id}/delete`);
        }
        this.showDeleteModal = false;
        this.deleteDoc = null;
        await this.fetchDocuments();
      } catch (e) {
        console.error('Failed to delete document', e);
        alert('Gagal menghapus dokumen: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },

    // Delete All Documents
    async confirmDeleteAll() {
      try {
        try {
          await api.delete('/documents/delete-all');
        } catch (e) {
          await api.post('/documents/delete-all');
        }
        this.showDeleteAllModal = false;
        await this.fetchDocuments();
      } catch (e) {
        console.error('Failed to delete all documents', e);
        alert('Gagal menghapus semua dokumen: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },
  },
};
</script>
