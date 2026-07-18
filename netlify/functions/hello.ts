import type { Context } from '@netlify/functions';

export default async (request: Request, context: Context) => {
  const url = new URL(request.url);
  const name = url.searchParams.get('name') || 'World';
  
  return new Response(
    JSON.stringify({ 
      message: `Hello, ${name}!`,
      timestamp: new Date().toISOString(),
      location: context.geo?.city || 'Unknown'
    }), 
    { 
      headers: { 
        'Content-Type': 'application/json',
        'Access-Control-Allow-Origin': '*'
      } 
    }
  );
};

export const config = {
  path: '/api/hello'
};