'use client';

import React, { useState } from 'react';
import { Project, Deployment } from '@/lib/api/types';
import { Badge } from '@/components/ui/badge';
import { LifecycleControls } from '@/features/deployments/lifecycle-controls';
import { ExternalLink, Radio, Layers, Github, Folder, HardDrive, GitBranch, Globe } from 'lucide-react';
import { ShareModal } from './share-modal';

interface ProjectHeaderProps {
  project: Project;
  onActionComplete: () => void;
  onError: (msg: string) => void;
  onDeploymentCreated?: (deployment: Deployment) => void;
}

export function ProjectHeader({
  project,
  onActionComplete,
  onError,
  onDeploymentCreated,
}: ProjectHeaderProps) {
  const [isShareModalOpen, setIsShareModalOpen] = useState(false);
  const services = project.services || [];

  // Determine the primary preview URL across running services.
  // Preview is ONLY displayed when the corresponding public service or project is confirmed running.
  let primaryPreviewUrl: string | null = null;
  const runningServices = services.filter((s) => s.status === 'running' || s.status === 'degraded');
  if (services.length > 0) {
    const frontendSvc = runningServices.find(
      (s) =>
        (s.role === 'frontend' || s.name.toLowerCase() === 'frontend') &&
        (s.public_exposed || s.preview_url || s.host_port)
    );

    if (frontendSvc) {
      primaryPreviewUrl = frontendSvc.preview_url || null;
    } else {
      const anyPublicSvc = runningServices.find(
        (s) => (s.public_exposed || s.role === 'frontend') && s.preview_url
      );
      if (anyPublicSvc) {
        primaryPreviewUrl = anyPublicSvc.preview_url || null;
      }
    }
  }

  // Fallback if not resolved from individual services: only for legacy single-service projects
  // strictly when project is confirmed running
  if (
    !primaryPreviewUrl &&
    services.length === 0 &&
    (project.status === 'running' || project.status === 'degraded' || project.status === 'partially_running') &&
    project.preview_url
  ) {
    primaryPreviewUrl = project.preview_url;
  };

  const getSourceIcon = () => {
    switch (project.source_type) {
      case 'github':
        return <Github className="w-3 h-3 text-neutral-400" />;
      case 'local_agent':
      case 'local_directory':
        return <Folder className="w-3 h-3 text-neutral-400" />;
      case 'local_upload':
      default:
        return <HardDrive className="w-3 h-3 text-neutral-400" />;
    }
  };

  const getSourceLabel = () => {
    switch (project.source_type) {
      case 'github':
        return project.source_reference || 'GitHub';
      case 'local_agent':
        return 'Local Agent Direct';
      case 'local_directory':
        return project.repository_path || 'Local Directory';
      case 'local_upload':
        return 'Uploaded Source';
      default:
        return project.source_type;
    }
  };

  return (
    <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 pb-4 border-b border-surface-border">
      <div className="space-y-1.5 min-w-0">
        <div className="flex items-center gap-3 flex-wrap">
          <h1 className="text-xl sm:text-2xl font-bold text-white tracking-tight truncate">
            {project.name}
          </h1>
          <Badge status={project.status} />

          {/* Primary Preview Link */}
          {primaryPreviewUrl && (
            <a
              href={primaryPreviewUrl}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full border border-emerald-500/40 bg-emerald-500/15 text-xs font-mono text-emerald-300 hover:text-emerald-100 hover:border-emerald-400 transition-all shadow-[0_0_12px_rgba(16,185,129,0.2)]"
              title="Open application preview in new tab"
            >
              <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse shadow-[0_0_6px_#34d399]" />
              <span className="font-semibold">Live Preview</span>
              <ExternalLink className="w-3 h-3 ml-0.5" />
            </a>
          )}

          {/* Share Preview Action */}
          <button
            type="button"
            onClick={() => setIsShareModalOpen(true)}
            className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full border border-indigo-500/40 bg-indigo-500/15 text-xs font-mono text-indigo-300 hover:text-indigo-100 hover:border-indigo-400 transition-all shadow-[0_0_12px_rgba(99,102,241,0.15)] cursor-pointer"
            title="Share preview via secure outbound tunnel"
          >
            <Globe className="w-3.5 h-3.5 text-indigo-400" />
            <span className="font-semibold">Share Preview</span>
          </button>
        </div>

        <div className="flex items-center gap-2.5 text-[11px] font-mono text-neutral-500 flex-wrap">
          <span>slug: {project.slug}</span>
          <span>•</span>
          <span className="inline-flex items-center gap-1 text-neutral-400">
            {getSourceIcon()}
            <span className="truncate max-w-xs">{getSourceLabel()}</span>
          </span>
          {project.branch && (
            <>
              <span>•</span>
              <span className="inline-flex items-center gap-1 text-neutral-400" title={`Git Branch: ${project.branch}`}>
                <GitBranch className="w-3 h-3 text-neutral-500" />
                <span>{project.branch}</span>
              </span>
            </>
          )}
          {services.length > 0 && (
            <>
              <span>•</span>
              <span className="inline-flex items-center gap-1 text-neutral-400">
                <Layers className="w-3 h-3 text-neutral-500" />
                <span>{services.length} {services.length === 1 ? 'service' : 'services'}</span>
              </span>
            </>
          )}
        </div>
      </div>

      {/* Project-wide Actions */}
      <LifecycleControls
        project={project}
        onActionComplete={onActionComplete}
        onError={onError}
        onDeploymentCreated={onDeploymentCreated}
      />

      {/* Public Share Modal */}
      <ShareModal
        isOpen={isShareModalOpen}
        onClose={() => setIsShareModalOpen(false)}
        project={project}
      />
    </div>
  );
}
