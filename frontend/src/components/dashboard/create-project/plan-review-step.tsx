'use client';

import React, { useState } from 'react';
import { DeploymentPlan, EnvironmentProvenance } from '@/lib/api/types';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { cn } from '@/lib/utils/cn';
import {
  GitCommit,
  Network,
  HardDrive,
  Workflow,
  ArrowRight,
  ArrowLeft,
  CheckCircle2,
  FileText,
  Pencil,
  Trash2,
  Plus,
  Eye,
  EyeOff,
  Search,
  X,
  Lock,
  Layers,
  Server,
  Sparkles,
} from 'lucide-react';

interface PlanReviewStepProps {
  deploymentPlan: DeploymentPlan;
  setDeploymentPlan: React.Dispatch<React.SetStateAction<DeploymentPlan | null>>;
  loading: boolean;
  onBack: () => void;
  onCancel: () => void;
  onDeploy: (e: React.FormEvent) => void;
}

export function PlanReviewStep({
  deploymentPlan,
  setDeploymentPlan,
  loading,
  onBack,
  onCancel,
  onDeploy,
}: PlanReviewStepProps) {
  // Editing state for existing environment variables
  const [editingEnvId, setEditingEnvId] = useState<string | null>(null);
  const [editKey, setEditKey] = useState('');
  const [editValue, setEditValue] = useState('');
  const [editIsSecret, setEditIsSecret] = useState(true);
  const [editScope, setEditScope] = useState<'runtime' | 'build' | 'both'>('runtime');
  const [editServiceName, setEditServiceName] = useState('');
  const [showEditPassword, setShowEditPassword] = useState(false);

  // New variable form state
  const [isAddingNew, setIsAddingNew] = useState(false);
  const [newKey, setNewKey] = useState('');
  const [newValue, setNewValue] = useState('');
  const [newIsSecret, setNewIsSecret] = useState(true);
  const [newScope, setNewScope] = useState<'runtime' | 'build' | 'both'>('runtime');
  const [newServiceName, setNewServiceName] = useState('');
  const [showNewPassword, setShowNewPassword] = useState(false);

  // Search and reveal state
  const [envSearch, setEnvSearch] = useState('');
  const [revealedKeys, setRevealedKeys] = useState<Record<string, boolean>>({});

  const startEditing = (env: EnvironmentProvenance) => {
    const id = `${env.service_name || 'root'}:${env.key}`;
    setEditingEnvId(id);
    setEditKey(env.key);
    setEditValue(env.value === '••••••••' ? '' : env.value);
    setEditIsSecret(env.is_secret ?? true);
    setEditScope((env.scope as any) || 'runtime');
    setEditServiceName(env.service_name || '');
    setShowEditPassword(false);
  };

  const cancelEditing = () => {
    setEditingEnvId(null);
  };

  const handleSaveEdit = (originalId: string) => {
    if (!editKey.trim()) return;

    setDeploymentPlan((prev) => {
      if (!prev) return prev;
      const currentList = prev.environment || [];
      const updated = currentList.map((env) => {
        const id = `${env.service_name || 'root'}:${env.key}`;
        if (id !== originalId) return env;
        return {
          ...env,
          key: editKey.trim().toUpperCase(),
          value: editValue,
          is_secret: editIsSecret,
          scope: editScope,
          service_name: editServiceName || undefined,
          active_value: 'user_edited',
          has_conflict: false,
        };
      });
      return { ...prev, environment: updated };
    });

    setEditingEnvId(null);
  };

  const handleDeleteEnv = (targetId: string) => {
    setDeploymentPlan((prev) => {
      if (!prev) return prev;
      const currentList = prev.environment || [];
      const updated = currentList.filter(
        (env) => `${env.service_name || 'root'}:${env.key}` !== targetId
      );
      return { ...prev, environment: updated };
    });
    if (editingEnvId === targetId) {
      setEditingEnvId(null);
    }
  };

  const handleAddNewEnv = (e: React.FormEvent) => {
    e.preventDefault();
    if (!newKey.trim() || !newValue) return;

    const newEntry: EnvironmentProvenance = {
      key: newKey.trim().toUpperCase(),
      value: newValue,
      is_secret: newIsSecret,
      scope: newScope,
      service_name: newServiceName || undefined,
      source_file: 'manual_override',
      active_value: 'user_edited',
      has_conflict: false,
      conflict_resolution: 'user_defined',
    };

    setDeploymentPlan((prev) => {
      if (!prev) return prev;
      const currentList = prev.environment || [];
      return {
        ...prev,
        environment: [newEntry, ...currentList],
      };
    });

    setNewKey('');
    setNewValue('');
    setNewIsSecret(true);
    setNewScope('runtime');
    setNewServiceName('');
    setIsAddingNew(false);
  };

  const toggleReveal = (id: string) => {
    setRevealedKeys((prev) => ({ ...prev, [id]: !prev[id] }));
  };

  const envList = deploymentPlan.environment || [];
  const filteredEnvList = envList.filter((env) => {
    if (!envSearch.trim()) return true;
    const q = envSearch.trim().toLowerCase();
    const keyMatch = env.key.toLowerCase().includes(q);
    const valMatch = env.value && env.value.toLowerCase().includes(q);
    const svcMatch = env.service_name ? env.service_name.toLowerCase().includes(q) : false;
    return keyMatch || valMatch || svcMatch;
  });
  return (
    <div className="space-y-5">
      {/* Header Card: Strategy & Revision */}
      <div className="p-4 rounded-lg bg-surface-elevated/70 border border-surface-border space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <span className="text-xs text-neutral-400 font-medium">Deployment Strategy:</span>
            <span
              className={cn(
                'px-2.5 py-0.5 rounded-full text-xs font-semibold uppercase tracking-wider border',
                deploymentPlan.strategy === 'compose'
                  ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/30'
                  : deploymentPlan.strategy === 'dockerfile'
                  ? 'bg-sky-500/10 text-sky-400 border-sky-500/30'
                  : 'bg-amber-500/10 text-amber-400 border-amber-500/30'
              )}
            >
              {deploymentPlan.strategy === 'compose'
                ? 'Docker Compose'
                : deploymentPlan.strategy === 'dockerfile'
                ? 'Dockerfile'
                : 'ForgeLAB Auto'}
            </span>
            <span className="text-xs text-neutral-500 font-mono">({deploymentPlan.topology})</span>
          </div>

          <div className="flex items-center gap-1.5 text-xs text-neutral-300 font-mono bg-black/40 px-2.5 py-1 rounded border border-neutral-800">
            <GitCommit className="w-3.5 h-3.5 text-neutral-400" />
            <span className="text-neutral-500">Revision:</span>
            <span className="text-primary-light font-semibold">
              {deploymentPlan.source_revision ? deploymentPlan.source_revision.substring(0, 8) : 'pinned'}
            </span>
          </div>
        </div>

        {/* Network & Volumes info */}
        <div className="flex flex-wrap items-center gap-4 text-xs text-neutral-400 pt-2 border-t border-surface-border/50">
          <div className="flex items-center gap-1.5">
            <Network className="w-3.5 h-3.5 text-emerald-400" />
            <span>Isolated Network:</span>
            <span className="font-mono text-neutral-300">{deploymentPlan.networks?.[0] || 'forgelab-net'}</span>
          </div>
          {deploymentPlan.volumes && deploymentPlan.volumes.length > 0 && (
            <div className="flex items-center gap-1.5">
              <HardDrive className="w-3.5 h-3.5 text-amber-400" />
              <span>Named Volumes:</span>
              <span className="font-mono text-neutral-300">{deploymentPlan.volumes.length} persistent</span>
            </div>
          )}
        </div>
      </div>

      {/* Execution Tiers / DAG */}
      {deploymentPlan.execution_tiers && deploymentPlan.execution_tiers.length > 0 && (
        <div className="p-4 rounded-lg bg-surface-elevated/40 border border-surface-border space-y-3">
          <div className="flex items-center gap-2 text-xs font-semibold text-white">
            <Workflow className="w-4 h-4 text-primary-light" />
            <span>Dependency Execution Stages (DAG)</span>
          </div>
          <p className="text-[11px] text-neutral-400">
            ForgeLAB enforces strict dependency startup ordering. Each tier must achieve healthy status before dependent tiers are launched.
          </p>
          <div className="flex flex-wrap items-center gap-2 pt-1">
            {deploymentPlan.execution_tiers.map((tier, idx) => (
              <React.Fragment key={idx}>
                <div className="flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-surface border border-surface-border text-xs font-mono">
                  <span className="text-primary-light font-bold">Tier {idx + 1}:</span>
                  <span className="text-neutral-200">{tier.join(', ')}</span>
                </div>
                {idx < deploymentPlan.execution_tiers.length - 1 && (
                  <ArrowRight className="w-3.5 h-3.5 text-neutral-500" />
                )}
              </React.Fragment>
            ))}
          </div>
        </div>
      )}

      {/* Services List */}
      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <span className="text-xs font-semibold text-white uppercase tracking-wider">
            Planned Services ({deploymentPlan.services.length})
          </span>
          <span className="text-[11px] text-neutral-400">
            Independent containers & logs per service
          </span>
        </div>

        <div className="space-y-2">
          {deploymentPlan.services.map((svc, idx) => (
            <div
              key={svc.name}
              className="p-3.5 rounded-lg bg-surface border border-surface-border space-y-2.5 text-xs"
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2 font-mono">
                  <span className="font-bold text-white text-sm">{svc.name}</span>
                  <span
                    className={cn(
                      'px-2 py-0.5 rounded text-[10px] font-semibold uppercase tracking-wider border',
                      svc.classification === 'infrastructure'
                        ? 'bg-amber-500/10 text-amber-400 border-amber-500/20'
                        : svc.classification === 'worker'
                        ? 'bg-purple-500/10 text-purple-400 border-purple-500/20'
                        : svc.classification === 'job'
                        ? 'bg-teal-500/10 text-teal-400 border-teal-500/20'
                        : 'bg-sky-500/10 text-sky-400 border-sky-500/20'
                    )}
                  >
                    {svc.classification}
                  </span>
                  <span className="text-neutral-500 text-[11px]">({svc.role})</span>
                </div>

                <div className="flex items-center gap-2 text-[11px]">
                  {svc.public_exposed ? (
                    <button
                      type="button"
                      onClick={() => {
                        setDeploymentPlan((prev) =>
                          prev
                            ? {
                                ...prev,
                                services: prev.services.map((s, i) =>
                                  i === idx ? { ...s, public_exposed: false } : s
                                ),
                              }
                            : prev
                        );
                      }}
                      className="px-2 py-0.5 rounded bg-emerald-500/10 hover:bg-emerald-500/20 text-emerald-400 border border-emerald-500/20 font-mono transition-colors cursor-pointer"
                      title="Click to toggle to Internal service (not exposed to internet)"
                    >
                      Public: :{svc.host_port || svc.internal_port} &rarr; :{svc.internal_port} (Click to make Internal)
                    </button>
                  ) : (
                    <button
                      type="button"
                      onClick={() => {
                        setDeploymentPlan((prev) =>
                          prev
                            ? {
                                ...prev,
                                services: prev.services.map((s, i) =>
                                  i === idx ? { ...s, public_exposed: true } : s
                                ),
                              }
                            : prev
                        );
                      }}
                      className="px-2 py-0.5 rounded bg-neutral-800 hover:bg-neutral-700 text-neutral-400 border border-neutral-700 font-mono transition-colors cursor-pointer"
                      title="Click to toggle to Public service (exposed with preview URL)"
                    >
                      Internal: {svc.name}:{svc.internal_port} (Click to expose Publicly)
                    </button>
                  )}
                </div>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 text-[11px] text-neutral-400 font-mono">
                <div>
                  <span className="text-neutral-500">Build: </span>
                  {svc.build_strategy === 'image' ? (
                    <span className="text-amber-400">Pre-built image ({svc.image})</span>
                  ) : svc.build_strategy === 'dockerfile' ? (
                    <span className="text-sky-300">Dockerfile ({svc.dockerfile_path || 'Dockerfile'})</span>
                  ) : (
                    <span className="text-emerald-400">ForgeLAB Generated ({svc.runtime_type})</span>
                  )}
                </div>

                {svc.depends_on && svc.depends_on.length > 0 && (
                  <div>
                    <span className="text-neutral-500">Depends on: </span>
                    <span className="text-primary-light">{svc.depends_on.join(', ')}</span>
                  </div>
                )}
              </div>

              {svc.volumes && svc.volumes.length > 0 && (
                <div className="text-[11px] text-neutral-400 font-mono bg-black/20 p-2 rounded border border-neutral-800/60">
                  <span className="text-neutral-500">Volumes: </span>
                  {svc.volumes.map((v) => `${v.source || v.name} -> ${v.target || v.container_path}${v.read_only ? ' (ro)' : ''}`).join(', ')}
                </div>
              )}
            </div>
          ))}
        </div>
      </div>

      {/* Environment Variables Provenance, Customization & Conflicts */}
      <div className="p-4 rounded-lg bg-surface border border-surface-border space-y-3.5 shadow-sm">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 border-b border-surface-border/60 pb-3">
          <div className="flex items-center gap-2">
            <div className="p-1 rounded bg-emerald-500/10 border border-emerald-500/20 text-emerald-400">
              <FileText className="w-4 h-4" />
            </div>
            <div>
              <div className="flex items-center gap-2">
                <span className="text-xs font-semibold text-white">
                  Environment Variables &amp; Secrets ({envList.length})
                </span>
                <span className="text-[10px] px-1.5 py-0.5 rounded bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 font-mono">
                  Editable
                </span>
              </div>
              <span className="text-[11px] text-neutral-400 block sm:inline">
                Imported from .env / Compose — review, edit or add project defaults before deployment
              </span>
            </div>
          </div>

          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => setIsAddingNew((prev) => !prev)}
            icon={<Plus className="w-3.5 h-3.5 text-emerald-400" />}
            className="h-7 text-xs px-2.5 self-start sm:self-auto"
          >
            {isAddingNew ? 'Close Form' : 'Add Variable'}
          </Button>
        </div>

        {/* Add New Variable Inline Form */}
        {isAddingNew && (
          <form
            onSubmit={handleAddNewEnv}
            className="p-3.5 rounded-lg border border-emerald-500/30 bg-surface-elevated/70 space-y-3 font-mono text-xs animate-in fade-in duration-150"
          >
            <div className="flex items-center justify-between text-[11px] font-semibold text-emerald-400">
              <span className="flex items-center gap-1.5">
                <Plus className="w-3.5 h-3.5" />
                <span>Add Custom Environment Variable</span>
              </span>
              <span className="text-[10px] text-neutral-400 font-sans">
                Saved &amp; encrypted on deployment
              </span>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div className="space-y-1">
                <label className="text-[10px] text-neutral-400 uppercase tracking-wider block">Target Service</label>
                <select
                  value={newServiceName}
                  onChange={(e) => setNewServiceName(e.target.value)}
                  className="w-full h-8 px-2.5 rounded border border-surface-border bg-surface text-xs font-mono text-white focus:outline-none focus:border-neutral-500"
                >
                  <option value="">Project Default (All Services)</option>
                  {deploymentPlan.services.map((svc) => (
                    <option key={svc.name} value={svc.name}>
                      Service: {svc.name} ({svc.role})
                    </option>
                  ))}
                </select>
              </div>

              <div className="space-y-1">
                <label className="text-[10px] text-neutral-400 uppercase tracking-wider block">Injection Scope</label>
                <select
                  value={newScope}
                  onChange={(e) => setNewScope(e.target.value as any)}
                  className="w-full h-8 px-2.5 rounded border border-surface-border bg-surface text-xs font-mono text-white focus:outline-none focus:border-neutral-500"
                >
                  <option value="runtime">Runtime Only (Container runtime)</option>
                  <option value="build">Build Time Only (Docker build args)</option>
                  <option value="both">Both (Build-time &amp; Runtime)</option>
                </select>
              </div>

              <div className="space-y-1">
                <label className="text-[10px] text-neutral-400 uppercase tracking-wider block">Variable Key</label>
                <Input
                  placeholder="e.g. DATABASE_URL"
                  value={newKey}
                  onChange={(e) => setNewKey(e.target.value)}
                  className="font-mono text-xs uppercase h-8"
                  required
                />
              </div>

              <div className="space-y-1">
                <label className="text-[10px] text-neutral-400 uppercase tracking-wider block">Variable Value</label>
                <div className="relative">
                  <Input
                    type={newIsSecret && !showNewPassword ? 'password' : 'text'}
                    placeholder="Enter value"
                    value={newValue}
                    onChange={(e) => setNewValue(e.target.value)}
                    className="font-mono text-xs h-8 pr-8"
                    required
                  />
                  {newIsSecret && (
                    <button
                      type="button"
                      onClick={() => setShowNewPassword((prev) => !prev)}
                      className="absolute right-2 top-1/2 -translate-y-1/2 text-neutral-400 hover:text-white"
                      title={showNewPassword ? 'Mask value' : 'Reveal value'}
                    >
                      {showNewPassword ? <EyeOff className="w-3.5 h-3.5" /> : <Eye className="w-3.5 h-3.5" />}
                    </button>
                  )}
                </div>
              </div>
            </div>

            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-2 border-t border-surface-border/60">
              <label className="flex items-center gap-2 text-xs text-neutral-400 cursor-pointer select-none">
                <input
                  type="checkbox"
                  checked={newIsSecret}
                  onChange={(e) => setNewIsSecret(e.target.checked)}
                  className="rounded bg-surface border-surface-border text-emerald-500 focus:ring-0"
                />
                <span className="flex items-center gap-1.5 text-xs font-mono text-neutral-300">
                  <Lock className="w-3 h-3 text-neutral-400" />
                  <span>AES-256-GCM Encrypted Secret</span>
                </span>
              </label>

              <div className="flex items-center gap-2">
                <Button type="button" size="sm" variant="ghost" onClick={() => setIsAddingNew(false)} className="h-7 text-xs">
                  Cancel
                </Button>
                <Button type="submit" size="sm" variant="primary" className="h-7 text-xs px-3">
                  Add Variable
                </Button>
              </div>
            </div>
          </form>
        )}

        {/* Filter / Search Bar if multiple variables */}
        {envList.length > 2 && (
          <div className="relative">
            <Search className="w-3.5 h-3.5 absolute left-3 top-1/2 -translate-y-1/2 text-neutral-500" />
            <input
              type="text"
              placeholder="Search variables by key, value, or service name..."
              value={envSearch}
              onChange={(e) => setEnvSearch(e.target.value)}
              className="w-full h-7 pl-8 pr-7 rounded border border-surface-border bg-surface-elevated/40 text-xs font-mono text-white placeholder-neutral-500 focus:outline-none focus:border-neutral-500"
            />
            {envSearch && (
              <button
                type="button"
                onClick={() => setEnvSearch('')}
                className="absolute right-2 top-1/2 -translate-y-1/2 text-neutral-400 hover:text-white"
              >
                <X className="w-3 h-3" />
              </button>
            )}
          </div>
        )}

        {/* List of Variables */}
        {filteredEnvList.length === 0 ? (
          <div className="p-4 rounded border border-dashed border-surface-border text-center text-xs text-neutral-400 font-mono">
            {envSearch ? `No variables match "${envSearch}"` : 'No environment variables discovered. Click "Add Variable" to define project defaults.'}
          </div>
        ) : (
          <div className="max-h-60 overflow-y-auto space-y-2 pr-1">
            {filteredEnvList.map((env) => {
              const compositeId = `${env.service_name || 'root'}:${env.key}`;
              const isEditing = editingEnvId === compositeId;
              const isRevealed = Boolean(revealedKeys[compositeId]);
              const isUserEdited = env.active_value === 'user_edited';

              if (isEditing) {
                return (
                  <div
                    key={compositeId}
                    className="p-3.5 rounded-lg border-l-2 border-emerald-500 bg-surface-elevated/80 space-y-3 font-mono text-xs"
                  >
                    <div className="flex items-center justify-between text-white font-bold">
                      <span className="flex items-center gap-1.5 text-emerald-400">
                        <Pencil className="w-3.5 h-3.5" />
                        <span>Edit Variable: {env.key}</span>
                      </span>
                      <span className="text-[10px] text-neutral-400 font-sans font-normal">
                        Pre-deployment edit
                      </span>
                    </div>

                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                      <div className="space-y-1">
                        <label className="text-[10px] text-neutral-400 uppercase tracking-wider block">Target Service</label>
                        <select
                          value={editServiceName}
                          onChange={(e) => setEditServiceName(e.target.value)}
                          className="w-full h-8 px-2.5 rounded border border-surface-border bg-surface text-xs font-mono text-white focus:outline-none focus:border-neutral-500"
                        >
                          <option value="">Project Default (All Services)</option>
                          {deploymentPlan.services.map((svc) => (
                            <option key={svc.name} value={svc.name}>
                              Service: {svc.name} ({svc.role})
                            </option>
                          ))}
                        </select>
                      </div>

                      <div className="space-y-1">
                        <label className="text-[10px] text-neutral-400 uppercase tracking-wider block">Injection Scope</label>
                        <select
                          value={editScope}
                          onChange={(e) => setEditScope(e.target.value as any)}
                          className="w-full h-8 px-2.5 rounded border border-surface-border bg-surface text-xs font-mono text-white focus:outline-none focus:border-neutral-500"
                        >
                          <option value="runtime">Runtime Only (Container runtime)</option>
                          <option value="build">Build Time Only (Docker build args)</option>
                          <option value="both">Both (Build-time &amp; Runtime)</option>
                        </select>
                      </div>

                      <div className="space-y-1">
                        <label className="text-[10px] text-neutral-400 uppercase tracking-wider block">Variable Key</label>
                        <Input
                          value={editKey}
                          onChange={(e) => setEditKey(e.target.value)}
                          className="font-mono text-xs uppercase h-8"
                          required
                        />
                      </div>

                      <div className="space-y-1">
                        <label className="text-[10px] text-neutral-400 uppercase tracking-wider block">Variable Value</label>
                        <div className="relative">
                          <Input
                            type={editIsSecret && !showEditPassword ? 'password' : 'text'}
                            value={editValue}
                            onChange={(e) => setEditValue(e.target.value)}
                            className="font-mono text-xs h-8 pr-8"
                            required
                          />
                          {editIsSecret && (
                            <button
                              type="button"
                              onClick={() => setShowEditPassword((prev) => !prev)}
                              className="absolute right-2 top-1/2 -translate-y-1/2 text-neutral-400 hover:text-white"
                              title={showEditPassword ? 'Mask value' : 'Reveal value'}
                            >
                              {showEditPassword ? <EyeOff className="w-3.5 h-3.5" /> : <Eye className="w-3.5 h-3.5" />}
                            </button>
                          )}
                        </div>
                      </div>
                    </div>

                    <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-2 border-t border-surface-border/60">
                      <label className="flex items-center gap-2 text-xs text-neutral-400 cursor-pointer select-none">
                        <input
                          type="checkbox"
                          checked={editIsSecret}
                          onChange={(e) => setEditIsSecret(e.target.checked)}
                          className="rounded bg-surface border-surface-border text-emerald-500 focus:ring-0"
                        />
                        <span className="flex items-center gap-1.5 text-xs font-mono text-neutral-300">
                          <Lock className="w-3 h-3 text-neutral-400" />
                          <span>AES-256-GCM Encrypted Secret</span>
                        </span>
                      </label>

                      <div className="flex items-center gap-2">
                        <Button type="button" size="sm" variant="ghost" onClick={cancelEditing} className="h-7 text-xs">
                          Cancel
                        </Button>
                        <Button
                          type="button"
                          size="sm"
                          variant="primary"
                          onClick={() => handleSaveEdit(compositeId)}
                          className="h-7 text-xs px-3"
                        >
                          Save Changes
                        </Button>
                      </div>
                    </div>
                  </div>
                );
              }

              return (
                <div
                  key={compositeId}
                  className="flex flex-col sm:flex-row sm:items-center justify-between p-2.5 rounded-lg bg-surface-elevated/40 border border-surface-border/60 text-xs font-mono gap-2 hover:bg-surface-elevated/70 transition-colors"
                >
                  <div className="flex items-center gap-2 overflow-hidden flex-wrap flex-1 min-w-0">
                    {/* Service / Project Default Badge */}
                    {env.service_name ? (
                      <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded border border-purple-500/30 bg-purple-500/10 text-[10px] text-purple-300 shrink-0">
                        <Server className="w-2.5 h-2.5" />
                        <span>{env.service_name}</span>
                      </span>
                    ) : (
                      <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded border border-neutral-700 bg-neutral-800 text-[10px] text-neutral-300 shrink-0">
                        <Layers className="w-2.5 h-2.5" />
                        <span>Project Default</span>
                      </span>
                    )}

                    {/* Scope Badge */}
                    <span
                      className={cn(
                        'px-1.5 py-0.5 rounded text-[10px] uppercase font-bold shrink-0 border',
                        env.scope === 'build'
                          ? 'bg-amber-500/10 text-amber-300 border-amber-500/20'
                          : env.scope === 'both'
                          ? 'bg-indigo-500/10 text-indigo-300 border-indigo-500/20'
                          : 'bg-blue-500/10 text-blue-300 border-blue-500/20'
                      )}
                    >
                      {env.scope || 'runtime'}
                    </span>

                    {/* Secret Badge */}
                    {env.is_secret && (
                      <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded border border-emerald-500/30 bg-emerald-500/10 text-[10px] text-emerald-400 shrink-0">
                        <Lock className="w-2.5 h-2.5" />
                        <span>secret</span>
                      </span>
                    )}

                    {/* Provenance Tag */}
                    {isUserEdited ? (
                      <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-blue-500/15 text-blue-300 border border-blue-500/30 text-[10px] font-semibold shrink-0">
                        <Sparkles className="w-2.5 h-2.5 text-blue-400" />
                        <span>User Edited</span>
                      </span>
                    ) : env.has_conflict ? (
                      <span className="px-1.5 py-0.5 rounded bg-amber-500/20 text-amber-300 border border-amber-500/30 text-[10px] shrink-0">
                        ForgeLAB Secret Preserved
                      </span>
                    ) : (
                      <span className="px-1.5 py-0.5 rounded bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-[10px] shrink-0">
                        Imported
                      </span>
                    )}

                    {/* Key = Value */}
                    <div className="flex items-center gap-1.5 min-w-0 truncate">
                      <span className="text-emerald-400 font-bold truncate">{env.key}</span>
                      <span className="text-neutral-500">=</span>
                      <span className="text-neutral-300 truncate max-w-[200px]">
                        {env.is_secret && !isRevealed ? '••••••••' : env.value}
                      </span>
                    </div>
                  </div>

                  {/* Actions & Source */}
                  <div className="flex items-center gap-1 shrink-0 self-end sm:self-auto">
                    {env.source_file && (
                      <span className="text-neutral-500 text-[10px] mr-1 hidden sm:inline">
                        {env.source_file}
                      </span>
                    )}

                    {/* Edit Action */}
                    <button
                      type="button"
                      onClick={() => startEditing(env)}
                      className="p-1.5 rounded text-neutral-400 hover:text-white hover:bg-surface-elevated transition-colors cursor-pointer"
                      title={`Edit ${env.key}`}
                    >
                      <Pencil className="w-3.5 h-3.5" />
                    </button>

                    {/* Reveal Action if Secret */}
                    {env.is_secret && (
                      <button
                        type="button"
                        onClick={() => toggleReveal(compositeId)}
                        className="p-1.5 rounded text-neutral-400 hover:text-white hover:bg-surface-elevated transition-colors cursor-pointer"
                        title={isRevealed ? 'Mask value' : 'Reveal value'}
                      >
                        {isRevealed ? <EyeOff className="w-3.5 h-3.5" /> : <Eye className="w-3.5 h-3.5" />}
                      </button>
                    )}

                    {/* Delete Action */}
                    <button
                      type="button"
                      onClick={() => handleDeleteEnv(compositeId)}
                      className="p-1.5 rounded text-neutral-400 hover:text-red-400 hover:bg-surface-elevated transition-colors cursor-pointer"
                      title={`Remove ${env.key}`}
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>

      {/* Sticky Actions */}
      <div className="sticky bottom-0 -mx-5 sm:-mx-6 -mb-5 sm:-mb-6 px-5 sm:px-6 py-3.5 bg-surface/95 backdrop-blur border-t border-surface-border flex items-center justify-between z-10 mt-6">
        <Button
          type="button"
          variant="ghost"
          size="sm"
          onClick={onBack}
          icon={<ArrowLeft className="w-3.5 h-3.5" />}
        >
          Back to Configuration
        </Button>
        <div className="flex items-center gap-2">
          <Button type="button" variant="ghost" size="sm" onClick={onCancel} disabled={loading}>
            Cancel
          </Button>
          <Button
            type="button"
            variant="primary"
            size="sm"
            onClick={onDeploy}
            loading={loading}
            icon={<CheckCircle2 className="w-3.5 h-3.5" />}
          >
            Deploy Project
          </Button>
        </div>
      </div>
    </div>
  );
}
