% text clean-up with cellfun and regexprep
raw = {"  Hello,   World!  ", "octave IS fun", "a man, a plan, a canal: panama"};
clean = cellfun(@(s) strtrim(regexprep(s, '\s+', ' ')), raw, "UniformOutput", false);
for k = 1:numel(clean)
  printf("[%s]\n", clean{k});
end
nopunct = regexprep(clean, '[^a-zA-Z ]', '');
printf("%s|", nopunct{:}); printf("\n");
words = strsplit(lower(nopunct{2}), " ");
caps = cellfun(@(w) [upper(w(1)) w(2:end)], words, "UniformOutput", false);
disp(strjoin(caps, " "));
letters = lower(regexprep(raw{3}, '[^a-zA-Z]', ''));
printf("%s %d\n", letters, strcmp(letters, fliplr(letters)));
counts = cellfun(@(s) numel(strsplit(s, " ")), clean);
disp(counts);
initials = cellfun(@(s) s(1), strsplit(clean{3}, " "), "UniformOutput", false); initials = [initials{:}];
disp(upper(initials));
vowels = cellfun(@(s) sum(ismember(lower(s), "aeiou")), clean);
disp(vowels);
snake = regexprep(lower(clean{2}), ' ', '_');
disp(snake);
disp(regexprep("2024-03-15", '(\d+)-(\d+)-(\d+)', '$3.$2.$1'));
