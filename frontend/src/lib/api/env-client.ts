import { apiFetch } from './base';
import { EnvVar, SetEnvInput } from './types';

export const envClient = {
  async list(projectId: string): Promise<EnvVar[]> {
    return apiFetch<EnvVar[]>(`/api/projects/${projectId}/env`);
  },

  async set(projectId: string, input: SetEnvInput): Promise<EnvVar> {
    return apiFetch<EnvVar>(`/api/projects/${projectId}/env`, {
      method: 'POST',
      body: JSON.stringify(input),
    });
  },

  async delete(
    projectId: string,
    key: string,
    serviceId?: string,
    redeploy?: boolean
  ): Promise<{ message: string; requires_redeploy?: boolean; requires_rebuild?: boolean; redeploy_triggered?: boolean; deployment_id?: string }> {
    const params = new URLSearchParams();
    if (serviceId) params.set('service_id', serviceId);
    if (redeploy) params.set('redeploy', 'true');
    const query = params.toString() ? `?${params.toString()}` : '';
    return apiFetch<{ message: string; requires_redeploy?: boolean; requires_rebuild?: boolean; redeploy_triggered?: boolean; deployment_id?: string }>(
      `/api/projects/${projectId}/env/${encodeURIComponent(key)}${query}`,
      {
        method: 'DELETE',
      }
    );
  },

  async importLocal(projectId: string): Promise<{ imported_count: number; message: string }> {
    return apiFetch<{ imported_count: number; message: string }>(`/api/projects/${projectId}/env/import`, {
      method: 'POST',
    });
  },
};
