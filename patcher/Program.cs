using System;
using Mono.Cecil;
using Mono.Cecil.Cil;

class Program
{
    static void Main(string[] args)
    {
        if (args.Length != 2)
        {
            Console.WriteLine("usage: patch.exe input.exe output.exe");
            return;
        }

        var asm = AssemblyDefinition.ReadAssembly(
            args[0],
            new ReaderParameters
            {
                ReadSymbols = false
            }
        );

        foreach (var module in asm.Modules)
        {
            foreach (var type in module.Types)
            {
                foreach (var method in type.Methods)
                {
                    if (!method.HasBody)
                        continue;

                    var il = method.Body.Instructions;
                    for (int i = 0; i < il.Count; i++)
                    {
                        var ins = il[i];
                        if (ins.OpCode != OpCodes.Ldstr)
                            continue;

                        if (ins.Operand is not string s)
                            continue;

                        string ns = s;

                        // 1️⃣ windows → linux
                        if (ns == "windows")
                        {
                            ns = "linux";
                        }

                        // 2️⃣ *.dll → *.so
                        if (ns.EndsWith(".dll", StringComparison.OrdinalIgnoreCase))
                        {
                            ns = ns.Substring(0, ns.Length - 4) + ".so";
                        }

                        if (ns != s)
                        {
                            ins.Operand = ns;
                        }
                    }
                }
            }
        }

        asm.Write(args[1]);
    }
}
