import { revalidatePath } from 'next/cache';

export default async function Home() {
  const res = await fetch('http://localhost:8080/api/prices', { cache: 'no-store' });
  const products = await res.json();

  // 🟢 LA MAGIA: Esta función viaja desde el navegador hasta el servidor de Go
  async function addProduct(formData: FormData) {
    'use server'; // Esto le dice a Next.js que ejecute esto de forma segura
    const url = formData.get('url');
    
    await fetch('http://localhost:8080/api/prices', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url })
    });
    
    // Recarga la pantalla para mostrar el producto nuevo al instante
    revalidatePath('/');
  }

  return (
    <main className="min-h-screen p-8 bg-gray-50 text-gray-900 font-sans">
      <div className="max-w-5xl mx-auto">
        
        <header className="mb-10">
          <h1 className="text-4xl font-extrabold text-indigo-700 tracking-tight">
             Monitor de Precios SaaS
          </h1>
          <p className="text-gray-500 mt-2">Sistema automatizado con Go y PostgreSQL</p>
        </header>

        {/* 🟢 EL FORMULARIO NUEVO */}
        <form action={addProduct} className="mb-10 flex gap-4 bg-white p-4 rounded-2xl shadow-sm border border-gray-100">
          <input 
            type="url" 
            name="url" 
            required 
            placeholder="Pega el link de Amazon aquí..." 
            className="flex-1 p-3 rounded-xl border border-gray-200 focus:ring-2 focus:ring-indigo-500 outline-none"
          />
          <button 
            type="submit" 
            className="bg-indigo-600 text-white px-8 py-3 rounded-xl font-bold hover:bg-indigo-700 transition-colors shadow-md"
          >
            + Rastrear
          </button>
        </form>

        <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
          {products.map((product: any, index: number) => (
            <div key={index} className="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 hover:shadow-xl transition-all duration-300 group">
              <h2 className="text-lg font-bold mb-3 text-gray-800 line-clamp-2 group-hover:text-indigo-600 transition-colors" title={product.name}>
                {product.name}
              </h2>
              
              <div className="mt-4 flex flex-col gap-4">
                <div className="flex items-end justify-between">
                  <span className="text-sm font-medium text-gray-400 uppercase tracking-wider">Precio Actual</span>
                  <p className={`text-4xl font-black ${product.price === 0 ? 'text-gray-300' : 'text-emerald-500'}`}>
                    ${product.price === 0 ? '...' : product.price}
                  </p>
                </div>
                
                <a 
                  href={product.url} 
                  target="_blank" 
                  rel="noopener noreferrer"
                  className="w-full text-center bg-indigo-50 text-indigo-700 px-4 py-3 rounded-xl font-bold hover:bg-indigo-600 hover:text-white transition-all"
                >
                  Ver en Tienda
                </a>
              </div>
            </div>
          ))}
        </div>

      </div>
    </main>
  );
}