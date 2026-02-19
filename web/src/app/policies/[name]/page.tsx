import { demoPolicies } from '@/lib/demo-data';
import PolicyDetailClient from './client';

export function generateStaticParams() {
  return demoPolicies.map((p) => ({ name: p.name }));
}

export default function PolicyDetailPage({ params }: { params: { name: string } }) {
  return <PolicyDetailClient name={params.name} />;
}
